package subscriptions

import (
	"context"
	"fmt"
	"time"

	"subscription-service/internal/entities"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{
		db: db,
	}
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (entities.Subscription, error) {
	var dto SubscriptionDTO
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&dto).Error
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("db.First error: %w", err)
	}

	entity, err := ToEntity(dto)
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("subscription.ToEntity error: %w", err)
	}

	return entity, nil
}

func (r *Repo) Create(ctx context.Context, subscription entities.Subscription) (entities.Subscription, error) {
	dto, err := FromEntity(subscription)
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("subscription.FromEntity error: %w", err)
	}

	if dto.ID == uuid.Nil {
		dto.ID = uuid.New()
	}
	if dto.CreatedAt.IsZero() {
		dto.CreatedAt = time.Now()
	}
	if dto.UpdatedAt.IsZero() {
		dto.UpdatedAt = time.Now()
	}

	err = r.db.WithContext(ctx).Create(&dto).Error
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("db.Create error: %w", err)
	}

	entity, err := ToEntity(dto)
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("subscription.ToEntity error: %w", err)
	}

	return entity, nil
}

func (r *Repo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&SubscriptionDTO{}).Error
}

func (r *Repo) Update(ctx context.Context, subscription entities.Subscription) (entities.Subscription, error) {
	dto, err := FromEntity(subscription)
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("subscription.FromEntity error: %w", err)
	}

	dto.UpdatedAt = time.Now()

	err = r.db.WithContext(ctx).Save(&dto).Error
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("db.Save error: %w", err)
	}

	entity, err := ToEntity(dto)
	if err != nil {
		return entities.Subscription{}, fmt.Errorf("subscription.ToEntity error: %w", err)
	}

	return entity, nil
}

func (r *Repo) List(ctx context.Context, req ListRequest) ([]entities.Subscription, int64, error) {
	var dtos []SubscriptionDTO
	var total int64

	query := r.db.WithContext(ctx).Model(&SubscriptionDTO{})

	if req.UserID != uuid.Nil {
		query = query.Where("user_id = ?", req.UserID)
	}
	if req.ServiceName != "" {
		query = query.Where("service_name = ?", req.ServiceName)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("db.Count error: %w", err)
	}

	if req.Limit > 0 {
		query = query.Limit(req.Limit)
	}
	if req.Offset > 0 {
		query = query.Offset(req.Offset)
	}

	err = query.Order("created_at DESC").Find(&dtos).Error
	if err != nil {
		return nil, 0, fmt.Errorf("db.Find error: %w", err)
	}

	entities := make([]entities.Subscription, len(dtos))
	for i, dto := range dtos {
		entity, err := ToEntity(dto)
		if err != nil {
			return nil, 0, fmt.Errorf("subscription.ToEntity error: %w", err)
		}
		entities[i] = entity
	}

	return entities, total, nil
}

func (r *Repo) CalculateTotalCost(ctx context.Context, req TotalCostRequest) (int, error) {
	var totalCost int

	query := r.db.WithContext(ctx).Model(&SubscriptionDTO{}).
		Select("COALESCE(SUM(price), 0)").
		Where("start_date <= ? AND (end_date IS NULL OR end_date >= ?)", req.EndDate, req.StartDate)

	if req.UserID != uuid.Nil {
		query = query.Where("user_id = ?", req.UserID)
	}
	if req.ServiceName != "" {
		query = query.Where("service_name = ?", req.ServiceName)
	}

	err := query.Scan(&totalCost).Error
	if err != nil {
		return 0, fmt.Errorf("db.Scan error: %w", err)
	}

	return totalCost, nil
}
