package models

import (
	"time"

	"github.com/google/uuid"
)

type AgentStatus string

const (
	AgentActive  AgentStatus = "active"
	AgentOffline AgentStatus = "offline"
)

type Agent struct {
	ID            uuid.UUID   `json:"id,omitempty" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name          string      `json:"name" gorm:"column:name"`
	Token         string      `json:"token" gorm:"column:token;uniqueIndex"`
	LastHeartbeat time.Time   `json:"last_heartbeat,omitempty" gorm:"column:last_heartbeat"`
	Status        AgentStatus `json:"status,omitempty" gorm:"type:agent_status;default:'active'"`
	Results       []Result    `json:"results" gorm:"foreignKey:AgentID;references:ID"`
}
