package repository

import (
	"time"

	models "aeza-checker/pkg/model"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AgentRepo struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewAgentRepo(db *gorm.DB, rdb *redis.Client) *AgentRepo {
	return &AgentRepo{db: db, rdb: rdb}
}

// Create создаёт нового агента и возвращает uuid
func (r *AgentRepo) Create(agent *models.Agent) (uuid.UUID, error) {
	if err := r.db.Create(agent).Error; err != nil {
		return uuid.Nil, err
	}
	return agent.ID, nil
}

// GetByID возвращает агента по UUID
func (r *AgentRepo) GetByID(id uuid.UUID) (models.Agent, error) {
	var agent models.Agent
	if err := r.db.First(&agent, "id = ?", id).Error; err != nil {
		return models.Agent{}, err
	}
	return agent, nil
}

// GetByToken возвращает агента по токену
func (r *AgentRepo) GetByToken(token string) (models.Agent, error) {
	var agent models.Agent
	if err := r.db.First(&agent, "token = ?", token).Error; err != nil {
		return models.Agent{}, err
	}
	return agent, nil
}

// Update обновляет агента
func (r *AgentRepo) Update(agent *models.Agent) error {
	return r.db.Model(agent).Updates(agent).Error
}

// Delete удаляет агента по UUID
func (r *AgentRepo) Delete(id uuid.UUID) error {
	return r.db.Where("id = ?", id).Delete(&models.Agent{}).Error
}

// List возвращает всех агентов, можно фильтровать по статусу
func (r *AgentRepo) List(status *string) ([]models.Agent, error) {
	var agents []models.Agent
	db := r.db
	if status != nil {
		db = db.Where("status = ?", *status)
	}
	if err := db.Find(&agents).Error; err != nil {
		return nil, err
	}
	return agents, nil
}

// UpdateHeartbeat обновляет время последнего сигнала агента
func (r *AgentRepo) UpdateHeartbeat(id uuid.UUID, t time.Time) error {
	return r.db.Model(&models.Agent{}).Where("id = ?", id).Update("last_heartbeat", t).Error
}

// SetStatus меняет статус агента
func (r *AgentRepo) SetStatus(id uuid.UUID, status string) error {
	return r.db.Model(&models.Agent{}).Where("id = ?", id).Update("status", status).Error
}
