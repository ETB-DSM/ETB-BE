package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"

	"github.com/Heiji57/ETB-BE/config"
	"github.com/Heiji57/ETB-BE/internal/domain"
	"github.com/Heiji57/ETB-BE/internal/infra"
	repository "github.com/Heiji57/ETB-BE/internal/repository/sqlc"
)

const sosNotifyTimeout = 60 * time.Second

// sosMailRetryDelays are the waits before the 2nd and 3rd send attempts.
var sosMailRetryDelays = []time.Duration{1 * time.Second, 2 * time.Second}

type SosService interface {
	Create(ctx context.Context, userID string, req domain.CreateSosRequest) (domain.SosResponse, error)
	CreateEmbedded(ctx context.Context, userID, deviceID string, req domain.EmbeddedCreateSosRequest) (domain.SosResponse, error)
	List(ctx context.Context, userID string) ([]domain.SosResponse, error)
}

type sosService struct {
	repo   *repository.Queries
	redis  *redis.Client
	mailer *infra.Mailer
	cfg    *config.Config
}

func NewSos(repo *repository.Queries, redis *redis.Client, mailer *infra.Mailer, cfg *config.Config) SosService {
	return &sosService{repo: repo, redis: redis, mailer: mailer, cfg: cfg}
}

func (s *sosService) Create(ctx context.Context, userID string, req domain.CreateSosRequest) (domain.SosResponse, error) {
	if _, err := s.repo.GetDevice(ctx, repository.GetDeviceParams{ID: req.DeviceID, UserID: userID}); err != nil {
		return domain.SosResponse{}, domain.ErrNotFound
	}
	return s.createEvent(ctx, userID, req.DeviceID, req.EventType, req.Latitude, req.Longitude, req.Battery)
}

func (s *sosService) CreateEmbedded(ctx context.Context, userID, deviceID string, req domain.EmbeddedCreateSosRequest) (domain.SosResponse, error) {
	return s.createEvent(ctx, userID, deviceID, req.EventType, req.Latitude, req.Longitude, req.Battery)
}

func (s *sosService) createEvent(ctx context.Context, userID, deviceID, eventType string, lat, lon float64, battery *int32) (domain.SosResponse, error) {
	var bat pgtype.Int4
	if battery != nil {
		bat = pgtype.Int4{Int32: *battery, Valid: true}
	}
	e, err := s.repo.CreateSosEvent(ctx, repository.CreateSosEventParams{
		UserID:    userID,
		DeviceID:  deviceID,
		EventType: eventType,
		Latitude:  lat,
		Longitude: lon,
		Battery:   bat,
	})
	if err != nil {
		return domain.SosResponse{}, domain.ErrInternalError
	}
	// The request context ends with the response, so notify on a detached context.
	go s.notifyGuardians(e)
	return domain.SosResponse{
		SosID:          e.ID,
		DeviceID:       e.DeviceID,
		EventType:      e.EventType,
		Latitude:       e.Latitude,
		Longitude:      e.Longitude,
		SentToGuardian: e.SentToGuardian,
		CreatedAt:      e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

func (s *sosService) List(ctx context.Context, userID string) ([]domain.SosResponse, error) {
	events, err := s.repo.ListSosEventsByUser(ctx, userID)
	if err != nil {
		return nil, domain.ErrInternalError
	}
	res := make([]domain.SosResponse, len(events))
	for i, e := range events {
		res[i] = domain.SosResponse{
			SosID:          e.ID,
			DeviceID:       e.DeviceID,
			EventType:      e.EventType,
			Latitude:       e.Latitude,
			Longitude:      e.Longitude,
			SentToGuardian: e.SentToGuardian,
			CreatedAt:      e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}
	return res, nil
}

// notifyGuardians emails every guardian with an email address about the SOS event,
// then marks the event sent_to_guardian if at least one email was delivered.
func (s *sosService) notifyGuardians(e repository.SosEvent) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("sos notify %s: panic: %v", e.ID, r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), sosNotifyTimeout)
	defer cancel()

	// Skip repeated SOS for the same user within the cooldown. On Redis errors, send anyway rather than miss an alert.
	key := fmt.Sprintf("sos:notify:%s", e.UserID)
	cooldown := time.Duration(s.cfg.Sos.NotifyCooldownMin) * time.Minute
	first, err := s.redis.SetNX(ctx, key, e.ID, cooldown).Result()
	if err != nil {
		log.Printf("sos notify %s: cooldown check failed, sending anyway: %v", e.ID, err)
	} else if !first {
		log.Printf("sos notify %s: skipped (cooldown)", e.ID)
		return
	}

	guardians, err := s.repo.ListGuardianEmailsByUser(ctx, e.UserID)
	if err != nil {
		log.Printf("sos notify %s: list guardians: %v", e.ID, err)
		return
	}
	if len(guardians) == 0 {
		log.Printf("sos notify %s: no guardian emails", e.ID)
		return
	}

	nickname := "사용자"
	if u, err := s.repo.GetUserByID(ctx, e.UserID); err == nil {
		nickname = u.Nickname
	}
	deviceName := "지팡이"
	if name, err := s.repo.GetDeviceName(ctx, e.DeviceID); err == nil {
		deviceName = name
	}
	var battery *int32
	if e.Battery.Valid {
		battery = &e.Battery.Int32
	}

	sent := 0
	for _, g := range guardians {
		if g.Email == nil {
			continue
		}
		subject, body := buildSosMail(sosMail{
			GuardianName: g.Name,
			UserNickname: nickname,
			DeviceName:   deviceName,
			EventType:    e.EventType,
			Latitude:     e.Latitude,
			Longitude:    e.Longitude,
			Battery:      battery,
			OccurredAt:   e.CreatedAt,
		})
		if s.sendWithRetry(ctx, *g.Email, subject, body) {
			sent++
		}
	}

	if sent > 0 {
		if err := s.repo.MarkSosSentToGuardian(ctx, e.ID); err != nil {
			log.Printf("sos notify %s: mark sent: %v", e.ID, err)
		}
	}
	log.Printf("sos notify %s: sent %d/%d", e.ID, sent, len(guardians))
}

// sendWithRetry tries up to 1+len(sosMailRetryDelays) times. Email addresses are not logged.
func (s *sosService) sendWithRetry(ctx context.Context, to, subject, body string) bool {
	for attempt := 0; ; attempt++ {
		err := s.mailer.Send(to, subject, body)
		if err == nil {
			return true
		}
		if attempt >= len(sosMailRetryDelays) {
			log.Printf("sos notify: send failed after %d attempts: %v", attempt+1, err)
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(sosMailRetryDelays[attempt]):
		}
	}
}
