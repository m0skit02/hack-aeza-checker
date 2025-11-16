package repository

import (
	models "aeza-checker/pkg/model"
	"errors"
	"time"

	"gorm.io/gorm"
)

type MetricRepo struct {
	db *gorm.DB
}

func NewMetricRepo(db *gorm.DB) *MetricRepo {
	return &MetricRepo{db: db}
}

// IncrementTodayChecks — увеличивает счётчик проверок за текущий день
func (r *MetricRepo) IncrementTodayChecks() error {
	today := time.Now().Truncate(24 * time.Hour)

	var metric models.DailyMetric
	err := r.db.Where("date = ?", today).First(&metric).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Если записи нет — создаём новую
			metric = models.DailyMetric{
				Date:        today,
				ChecksCount: 1,
			}
			return r.db.Create(&metric).Error
		}
		// Ошибка не связана с отсутствием записи
		return err
	}

	// Если запись уже существует — обновляем счётчик
	return r.db.Model(&metric).
		UpdateColumn("checks_count", gorm.Expr("checks_count + 1")).Error
}

// GetAll — получить все метрики (по убыванию даты)
func (r *MetricRepo) GetAll() ([]models.DailyMetric, error) {
	var metrics []models.DailyMetric
	if err := r.db.Order("date DESC").Find(&metrics).Error; err != nil {
		return nil, err
	}
	return metrics, nil
}
