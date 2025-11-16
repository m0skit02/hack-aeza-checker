package service

import (
	models "aeza-checker/pkg/model"
	"aeza-checker/pkg/repository"
	"github.com/google/uuid"
)

type ResultService struct {
	repo       repository.Result
	metricRepo repository.Metrics
}

func NewResultService(repo repository.Result, metricRepo repository.Metrics) *ResultService {
	return &ResultService{
		repo:       repo,
		metricRepo: metricRepo,
	}
}

func (s *ResultService) SaveResult(result *models.Result) error {
	err := s.repo.SaveResult(result)
	if err != nil {
		return err
	}

	_ = s.metricRepo.IncrementTodayChecks()
	return nil
}

func (s *ResultService) GetResultsByTaskID(taskID uuid.UUID) ([]models.Result, error) {
	return s.repo.GetResultsByTaskID(taskID)
}

func (s *ResultService) GetLatestByAgent(agentID uuid.UUID, limit int) ([]models.Result, error) {
	return s.repo.GetLatestByAgent(agentID, limit)
}

func (s *ResultService) GetAll() ([]models.Result, error) {
	return s.repo.GetAll()
}

func (s *ResultService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
