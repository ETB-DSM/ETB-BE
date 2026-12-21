package service

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Heiji57/ETB-BE/internal/domain"
)

// Runs only when TEST_REDIS_ADDR points to a disposable Redis (e.g. localhost:6390). The DB is flushed.
func newTestCodeStore(t *testing.T) *guardianCodeStore {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR not set")
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr, DB: 15})
	t.Cleanup(func() { rdb.FlushDB(context.Background()); rdb.Close() })
	if err := rdb.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("redis: %v", err)
	}
	return &guardianCodeStore{redis: rdb, ttl: 5 * time.Minute}
}

func TestGuardianCodeIssueAndConsumeOnce(t *testing.T) {
	s, ctx := newTestCodeStore(t), context.Background()
	code, err := s.Issue(ctx, "u1", "g@x.com")
	if err != nil || len(code) != 6 {
		t.Fatalf("Issue = %q, %v", code, err)
	}
	if err := s.Consume(ctx, "u2", "g@x.com", code); !errors.Is(err, domain.ErrInvalidVerifyCode) {
		t.Errorf("other user consume = %v, want invalid", err)
	}
	if err := s.Consume(ctx, "u1", "g@x.com", code); err != nil {
		t.Fatalf("Consume = %v", err)
	}
	if err := s.Consume(ctx, "u1", "g@x.com", code); !errors.Is(err, domain.ErrInvalidVerifyCode) {
		t.Errorf("second consume = %v, want invalid", err)
	}
}

func TestGuardianCodeResendCooldown(t *testing.T) {
	s, ctx := newTestCodeStore(t), context.Background()
	if _, err := s.Issue(ctx, "u1", "g@x.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Issue(ctx, "u1", "g@x.com"); !errors.Is(err, domain.ErrTooManyRequests) {
		t.Errorf("resend within cooldown = %v, want too many", err)
	}
	s.Discard(ctx, "u1", "g@x.com")
	if _, err := s.Issue(ctx, "u1", "g@x.com"); err != nil {
		t.Errorf("issue after discard = %v", err)
	}
}

func TestGuardianCodeHourlyLimit(t *testing.T) {
	s, ctx := newTestCodeStore(t), context.Background()
	for i := 0; i < guardianCodeHourlyLimit; i++ {
		if _, err := s.Issue(ctx, "u1", string(rune('a'+i))+"@x.com"); err != nil {
			t.Fatalf("issue %d = %v", i, err)
		}
	}
	if _, err := s.Issue(ctx, "u1", "z@x.com"); !errors.Is(err, domain.ErrTooManyRequests) {
		t.Errorf("issue over hourly limit = %v, want too many", err)
	}
	// 카운터에는 항상 만료가 걸려 있어야 한다(영구 제한 방지). 이후 증가로 만료가 연장되지도 않는다.
	if ttl := s.redis.TTL(ctx, guardianCodeHourlyKey("u1")).Val(); ttl <= 0 || ttl > time.Hour {
		t.Errorf("hourly counter TTL = %v, want (0, 1h]", ttl)
	}
}

func TestGuardianCodeMaxAttempts(t *testing.T) {
	s, ctx := newTestCodeStore(t), context.Background()
	code, _ := s.Issue(ctx, "u1", "g@x.com")
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < guardianCodeMaxAttempts; i++ {
		if err := s.Consume(ctx, "u1", "g@x.com", wrong); !errors.Is(err, domain.ErrInvalidVerifyCode) {
			t.Fatalf("wrong attempt %d = %v", i, err)
		}
	}
	if err := s.Consume(ctx, "u1", "g@x.com", code); !errors.Is(err, domain.ErrInvalidVerifyCode) {
		t.Errorf("correct code after max attempts = %v, want invalid", err)
	}
}

func TestGuardianCodeReissueResetsAttempts(t *testing.T) {
	s, ctx := newTestCodeStore(t), context.Background()
	_, _ = s.Issue(ctx, "u1", "g@x.com")
	for i := 0; i < guardianCodeMaxAttempts-1; i++ {
		_ = s.Consume(ctx, "u1", "g@x.com", "xxxxxx")
	}
	s.redis.Del(ctx, guardianCodeCooldownKey("u1", "g@x.com"))
	code, err := s.Issue(ctx, "u1", "g@x.com")
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Consume(ctx, "u1", "g@x.com", "xxxxxx")
	if err := s.Consume(ctx, "u1", "g@x.com", code); err != nil {
		t.Errorf("consume after reissue = %v", err)
	}
}
