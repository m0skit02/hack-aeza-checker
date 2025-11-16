package repository

import (
	models "aeza-checker/pkg/model"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ResultRepo struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewResultRepo(db *gorm.DB, rdb *redis.Client) *ResultRepo {
	return &ResultRepo{db: db, rdb: rdb}
}

// Основные функции с результатами

func (r *ResultRepo) SaveResult(result *models.Result) error {
	return r.db.Save(&result).Error
}

func (r *ResultRepo) GetResultsByTaskID(taskID uuid.UUID) ([]models.Result, error) {
	var results []models.Result
	if err := r.db.
		Preload("Task").
		Preload("Agent").
		Where("task_id = ?", taskID).
		Order("completed_at DESC").
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *ResultRepo) GetAll() ([]models.Result, error) {
	var results []models.Result
	if err := r.db.
		Preload("Task").
		Preload("Agent").
		Order("completed_at DESC").
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *ResultRepo) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Result{}, "id = ?", id).Error
}

// TODO. Возможный функционал для разбавления фронта какой-нибудь инфой

func (r *ResultRepo) GetLatestByAgent(agentID uuid.UUID, limit int) ([]models.Result, error) {
	var results []models.Result
	if err := r.db.
		Preload("Task").
		Preload("Agent").
		Where("agent_id = ?", agentID).
		Order("completed_at DESC").
		Limit(limit).
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}
