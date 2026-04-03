package rides

import (
	"context"

	"admin-service/internal/models"
)

type repository interface {
	GetActiveRides(ctx context.Context, page, pageSize int) ([]models.ActiveRide, error)
	GetActiveRidesCount(ctx context.Context) (int, error)
}

type service struct {
	repo repository
}

func NewService(repo repository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetActiveRides(
	ctx context.Context,
	page, pageSize int,
) (*models.ActiveRidesResponse, error) {
	rides, err := s.repo.GetActiveRides(ctx, page, pageSize)
	if err != nil {
		return nil, err
	}

	count, err := s.repo.GetActiveRidesCount(ctx)
	if err != nil {
		return nil, err
	}

	return &models.ActiveRidesResponse{
		Rides:      rides,
		TotalCount: count,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}
