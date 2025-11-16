package models

import (
	"github.com/google/uuid"
	"time"
)

type DailyMetric struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Date        time.Time `gorm:"uniqueIndex;type:date" json:"date"`
	ChecksCount int       `json:"checks_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
