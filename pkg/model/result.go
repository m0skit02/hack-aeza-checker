package models

import (
	"time"

	"github.com/google/uuid"
)

type Result struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	TaskID      uuid.UUID `json:"task_id" gorm:"column:task_id"`
	AgentID     uuid.UUID `json:"agent_id" gorm:"column:agent_id"`
	ResultData  string    `json:"result_data" gorm:"type:jsonb"`
	CompletedAt time.Time `json:"completed_at" gorm:"column:completed_at"`

	Task  Task  `json:"task" gorm:"foreignKey:TaskID;references:ID"`
	Agent Agent `json:"agent" gorm:"foreignKey:AgentID;references:ID"`
}
