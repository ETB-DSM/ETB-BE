package service

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"github.com/Heiji57/ETB-BE/config"
	"github.com/Heiji57/ETB-BE/internal/domain"
	"github.com/Heiji57/ETB-BE/internal/infra"
	repository "github.com/Heiji57/ETB-BE/internal/repository/sqlc"
)

// noGuardianID is used as exclude_id when checking duplicates for a new guardian.
const noGuardianID = "00000000-0000-0000-0000-000000000000"

type GuardianService interface {
	SendCode(ctx context.Context, userID string, req domain.SendGuardianCodeRequest) (domain.SendGuardianCodeResponse, error)
	Create(ctx context.Context, userID string, req domain.CreateGuardianRequest) (domain.GuardianResponse, error)
	List(ctx context.Context, userID string) ([]domain.GuardianResponse, error)
	Update(ctx context.Context, userID, guardianID string, req domain.UpdateGuardianRequest) (domain.GuardianResponse, error)
	Delete(ctx context.Context, userID, guardianID string) error
}

type guardianService struct {
	repo      *repository.Queries
	codes     *guardianCodeStore
	mailer    *infra.Mailer
	expireMin int
}

func NewGuardian(repo *repository.Queries, rdb *redis.Client, mailer *infra.Mailer, cfg *config.Config) GuardianService {
	return &guardianService{
		repo:      repo,
		codes:     &guardianCodeStore{redis: rdb, ttl: time.Duration(cfg.Email.CodeExpireMin) * time.Minute},
		mailer:    mailer,
		expireMin: cfg.Email.CodeExpireMin,
	}
}

// SendCode emails a verification code to the guardian's address.
// Duplicates are not checked here: an existing unverified guardian is verified with the same address.
func (s *guardianService) SendCode(ctx context.Context, userID string, req domain.SendGuardianCodeRequest) (domain.SendGuardianCodeResponse, error) {
	email := domain.NormalizeEmail(req.Email)
	user, err := s.getUser(ctx, userID)
	if err != nil {
		return domain.SendGuardianCodeResponse{}, err
	}
	if domain.NormalizeEmail(user.Email) == email {
		return domain.SendGuardianCodeResponse{}, domain.ErrGuardianEmailIsSelf
	}

	code, err := s.codes.Issue(ctx, userID, email)
	if err != nil {
		return domain.SendGuardianCodeResponse{}, err
	}
	subject, body := buildGuardianCodeMail(user.Nickname, code, s.expireMin)
	if err := s.mailer.Send(strings.TrimSpace(req.Email), subject, body); err != nil {
		log.Printf("guardian code mail to user %s: %v", userID, err)
		s.codes.Discard(ctx, userID, email)
		return domain.SendGuardianCodeResponse{}, domain.ErrInternalError
	}
	return domain.SendGuardianCodeResponse{
		Message:        "인증 코드가 발송되었습니다.",
		ExpiresInSec:   s.expireMin * 60,
		ResendAfterSec: int(guardianCodeResendAfter / time.Second),
	}, nil
}

func (s *guardianService) Create(ctx context.Context, userID string, req domain.CreateGuardianRequest) (domain.GuardianResponse, error) {
	count, err := s.repo.CountGuardiansByUser(ctx, userID)
	if err != nil {
		return domain.GuardianResponse{}, domain.ErrInternalError
	}
	if count >= 5 {
		return domain.GuardianResponse{}, domain.ErrGuardianLimitExceeded
	}

	// 검사가 모두 통과한 뒤에 코드를 소모한다(검사 실패로 코드를 잃지 않도록).
	email := domain.NormalizeEmail(req.Email)
	if err := s.checkEmail(ctx, userID, email, noGuardianID); err != nil {
		return domain.GuardianResponse{}, err
	}
	if err := s.codes.Consume(ctx, userID, email, req.Code); err != nil {
		return domain.GuardianResponse{}, err
	}

	stored := strings.TrimSpace(req.Email)
	g, err := s.repo.CreateGuardian(ctx, repository.CreateGuardianParams{
		UserID:        userID,
		Name:          req.Name,
		Email:         &stored,
		EmailVerified: true,
	})
	if err != nil {
		return domain.GuardianResponse{}, domain.ErrInternalError
	}
	return toGuardianResponse(g), nil
}

func (s *guardianService) List(ctx context.Context, userID string) ([]domain.GuardianResponse, error) {
	guardians, err := s.repo.ListGuardiansByUser(ctx, userID)
	if err != nil {
		return nil, domain.ErrInternalError
	}
	res := make([]domain.GuardianResponse, len(guardians))
	for i, g := range guardians {
		res[i] = toGuardianResponse(g)
	}
	return res, nil
}

func (s *guardianService) Update(ctx context.Context, userID, guardianID string, req domain.UpdateGuardianRequest) (domain.GuardianResponse, error) {
	if !req.Valid() {
		return domain.GuardianResponse{}, domain.ErrInvalidRequest
	}
	g, err := s.repo.GetGuardian(ctx, repository.GetGuardianParams{ID: guardianID, UserID: userID})
	if err != nil {
		return domain.GuardianResponse{}, domain.ErrNotFound
	}

	params := repository.UpdateGuardianParams{
		ID:            g.ID,
		UserID:        userID,
		Name:          g.Name,
		Email:         g.Email,
		EmailVerified: g.EmailVerified,
	}
	if req.Name != nil {
		params.Name = *req.Name
	}
	if req.Email != nil {
		// 같은 주소로 보내면 기존 미인증 보호자를 인증하는 것이다.
		email := domain.NormalizeEmail(*req.Email)
		if err := s.checkEmail(ctx, userID, email, g.ID); err != nil {
			return domain.GuardianResponse{}, err
		}
		if err := s.codes.Consume(ctx, userID, email, *req.Code); err != nil {
			return domain.GuardianResponse{}, err
		}
		stored := strings.TrimSpace(*req.Email)
		params.Email = &stored
		params.EmailVerified = true
	}

	updated, err := s.repo.UpdateGuardian(ctx, params)
	if err != nil {
		return domain.GuardianResponse{}, domain.ErrInternalError
	}
	return toGuardianResponse(updated), nil
}

func (s *guardianService) Delete(ctx context.Context, userID, guardianID string) error {
	if _, err := s.repo.GetGuardian(ctx, repository.GetGuardianParams{ID: guardianID, UserID: userID}); err != nil {
		return domain.ErrNotFound
	}
	if err := s.repo.DeleteGuardian(ctx, repository.DeleteGuardianParams{ID: guardianID, UserID: userID}); err != nil {
		return domain.ErrInternalError
	}
	return nil
}

// checkEmail rejects the account's own email and an email already used by another guardian of this user.
// email must be normalized. excludeID is the guardian being edited (noGuardianID for a new one).
func (s *guardianService) checkEmail(ctx context.Context, userID, email, excludeID string) error {
	user, err := s.getUser(ctx, userID)
	if err != nil {
		return err
	}
	if domain.NormalizeEmail(user.Email) == email {
		return domain.ErrGuardianEmailIsSelf
	}
	exists, err := s.repo.ExistsGuardianEmail(ctx, repository.ExistsGuardianEmailParams{
		UserID:    userID,
		Email:     email,
		ExcludeID: excludeID,
	})
	if err != nil {
		return domain.ErrInternalError
	}
	if exists {
		return domain.ErrGuardianEmailDuplicate
	}
	return nil
}

func (s *guardianService) getUser(ctx context.Context, userID string) (repository.User, error) {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.User{}, domain.ErrNotFound
		}
		return repository.User{}, domain.ErrInternalError
	}
	return u, nil
}

func toGuardianResponse(g repository.Guardian) domain.GuardianResponse {
	return domain.GuardianResponse{
		GuardianID:    g.ID,
		Name:          g.Name,
		Phone:         "",
		Email:         g.Email,
		EmailVerified: g.EmailVerified,
	}
}
