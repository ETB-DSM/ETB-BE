package service

import (
	"context"

	"github.com/Heiji57/ETB-BE/internal/domain"
	repository "github.com/Heiji57/ETB-BE/internal/repository/sqlc"
)

type GuardianService interface {
	Create(ctx context.Context, userID string, req domain.CreateGuardianRequest) (domain.GuardianResponse, error)
	List(ctx context.Context, userID string) ([]domain.GuardianResponse, error)
	Update(ctx context.Context, userID, guardianID string, req domain.UpdateGuardianRequest) (domain.GuardianResponse, error)
	Delete(ctx context.Context, userID, guardianID string) error
}

type guardianService struct {
	repo *repository.Queries
}

func NewGuardian(repo *repository.Queries) GuardianService {
	return &guardianService{repo: repo}
}

func (s *guardianService) Create(ctx context.Context, userID string, req domain.CreateGuardianRequest) (domain.GuardianResponse, error) {
	count, err := s.repo.CountGuardiansByUser(ctx, userID)
	if err != nil {
		return domain.GuardianResponse{}, domain.ErrInternalError
	}
	if count >= 5 {
		return domain.GuardianResponse{}, domain.ErrGuardianLimitExceeded
	}

	g, err := s.repo.CreateGuardian(ctx, repository.CreateGuardianParams{
		UserID: userID,
		Name:   req.Name,
		Phone:  req.Phone,
		Email:  emailOrNil(req.Email),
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
		ID:     g.ID,
		UserID: userID,
		Name:   g.Name,
		Phone:  g.Phone,
		Email:  g.Email,
	}
	if req.Name != nil {
		params.Name = *req.Name
	}
	if req.Phone != nil {
		params.Phone = *req.Phone
	}
	if req.Email != nil {
		params.Email = emailOrNil(*req.Email)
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

func toGuardianResponse(g repository.Guardian) domain.GuardianResponse {
	return domain.GuardianResponse{GuardianID: g.ID, Name: g.Name, Phone: g.Phone, Email: g.Email}
}

// emailOrNil stores an empty email as NULL.
func emailOrNil(email string) *string {
	if email == "" {
		return nil
	}
	return &email
}
