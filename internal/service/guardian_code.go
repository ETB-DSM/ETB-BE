package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Heiji57/ETB-BE/internal/domain"
)

const (
	guardianCodeResendAfter = 60 * time.Second // 같은 이메일로 다시 받기까지 대기
	guardianCodeHourlyLimit = 10               // 사용자당 1시간 발송 상한
	guardianCodeMaxAttempts = 5                // 틀리면 코드를 지우는 횟수
)

// guardianCodeStore keeps guardian email verification codes in Redis.
// Keys are scoped by user, so a code issued to one user cannot register a guardian for another.
// email must already be normalized (domain.NormalizeEmail).
type guardianCodeStore struct {
	redis *redis.Client
	ttl   time.Duration
}

func guardianCodeKey(userID, email string) string {
	return fmt.Sprintf("guardian-code:%s:%s", userID, email)
}

func guardianCodeAttemptsKey(userID, email string) string {
	return fmt.Sprintf("guardian-code-attempts:%s:%s", userID, email)
}

func guardianCodeCooldownKey(userID, email string) string {
	return fmt.Sprintf("guardian-code-cooldown:%s:%s", userID, email)
}

func guardianCodeHourlyKey(userID string) string {
	return fmt.Sprintf("guardian-code-hourly:%s", userID)
}

// Issue applies the resend cooldown and hourly limit, then stores a fresh code
// and resets the wrong-attempt counter.
func (s *guardianCodeStore) Issue(ctx context.Context, userID, email string) (string, error) {
	ok, err := s.redis.SetNX(ctx, guardianCodeCooldownKey(userID, email), 1, guardianCodeResendAfter).Result()
	if err != nil {
		return "", domain.ErrInternalError
	}
	if !ok {
		return "", domain.ErrTooManyRequests
	}

	// 증가와 만료 설정을 한 트랜잭션으로 보내, 만료 없이 남아 영구 제한되는 키가 생기지 않게 한다.
	hourlyKey := guardianCodeHourlyKey(userID)
	pipe := s.redis.TxPipeline()
	incr := pipe.Incr(ctx, hourlyKey)
	pipe.ExpireNX(ctx, hourlyKey, time.Hour)
	if _, err := pipe.Exec(ctx); err != nil {
		return "", domain.ErrInternalError
	}
	if incr.Val() > guardianCodeHourlyLimit {
		return "", domain.ErrTooManyRequests
	}

	code, err := generateCode()
	if err != nil {
		return "", domain.ErrInternalError
	}
	pipe = s.redis.TxPipeline()
	pipe.Set(ctx, guardianCodeKey(userID, email), code, s.ttl)
	pipe.Del(ctx, guardianCodeAttemptsKey(userID, email))
	if _, err := pipe.Exec(ctx); err != nil {
		return "", domain.ErrInternalError
	}
	return code, nil
}

// Discard removes the code and the cooldown, e.g. when the mail could not be sent,
// so the user can ask again right away.
func (s *guardianCodeStore) Discard(ctx context.Context, userID, email string) {
	s.redis.Del(ctx,
		guardianCodeKey(userID, email),
		guardianCodeAttemptsKey(userID, email),
		guardianCodeCooldownKey(userID, email),
	)
}

// Consume checks the code and deletes it on success, so it can be used only once.
// After guardianCodeMaxAttempts wrong codes the stored code is deleted and a new one must be issued.
func (s *guardianCodeStore) Consume(ctx context.Context, userID, email, code string) error {
	key := guardianCodeKey(userID, email)
	attemptsKey := guardianCodeAttemptsKey(userID, email)

	stored, err := s.redis.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return domain.ErrInvalidVerifyCode
	}
	if err != nil {
		return domain.ErrInternalError
	}

	if subtle.ConstantTimeCompare([]byte(stored), []byte(code)) != 1 {
		pipe := s.redis.TxPipeline()
		incr := pipe.Incr(ctx, attemptsKey)
		pipe.ExpireNX(ctx, attemptsKey, s.ttl)
		if _, err := pipe.Exec(ctx); err != nil {
			return domain.ErrInternalError
		}
		if incr.Val() >= guardianCodeMaxAttempts {
			s.redis.Del(ctx, key, attemptsKey)
		}
		return domain.ErrInvalidVerifyCode
	}

	// 동시에 같은 코드로 들어온 요청 중 하나만 통과시킨다.
	deleted, err := s.redis.Del(ctx, key).Result()
	if err != nil {
		return domain.ErrInternalError
	}
	if deleted == 0 {
		return domain.ErrInvalidVerifyCode
	}
	s.redis.Del(ctx, attemptsKey)
	return nil
}
