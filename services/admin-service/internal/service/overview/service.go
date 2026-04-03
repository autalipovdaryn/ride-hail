package overview

import (
	"admin-service/internal/models"
	"context"
	"time"
)

type repository interface {
	GetMetrics(ctx context.Context) (models.Metrics, error)
	GetDriverDistribution(ctx context.Context) (map[string]int, error)
	GetHotspots(ctx context.Context) ([]models.Hotspot, error)
}

type service struct {
	repo repository
}

func NewService(repo repository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetOverview(ctx context.Context) (*models.OverviewResponse, error) {

	metrics, err := s.repo.GetMetrics(ctx)
	if err != nil {
		return nil, err
	}

	distribution, err := s.repo.GetDriverDistribution(ctx)
	if err != nil {
		return nil, err
	}

	hotspots, err := s.repo.GetHotspots(ctx)
	if err != nil {
		return nil, err
	}

	return &models.OverviewResponse{
		Timestamp:          time.Now(),
		Metrics:            metrics,
		DriverDistribution: distribution,
		Hotspots:           hotspots,
	}, nil
}
