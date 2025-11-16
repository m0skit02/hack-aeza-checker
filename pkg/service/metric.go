package service

import (
	models "aeza-checker/pkg/model"
	"aeza-checker/pkg/repository"
)

type MetricsService struct {
	repo repository.Metrics
}

func NewMetricsService(repo repository.Metrics) *MetricsService {
	return &MetricsService{repo: repo}
}

func (s *MetricsService) IncrementTodayChecks() error {
	return s.repo.IncrementTodayChecks()
}

func (s *MetricsService) GetAll() ([]models.DailyMetric, error) {
	return s.repo.GetAll()
}
