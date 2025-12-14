package subscriptions

import (
	"time"

	"subscription-service/internal/entities"

	"github.com/google/uuid"
)

type SubscriptionDTO struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ServiceName string     `gorm:"type:varchar(255);not null"`
	Price       int        `gorm:"type:integer;not null"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index"`
	StartDate   time.Time  `gorm:"type:date;not null;index"`
	EndDate     *time.Time `gorm:"type:date;index"`
	CreatedAt   time.Time  `gorm:"type:timestamp;not null;default:now()"`
	UpdatedAt   time.Time  `gorm:"type:timestamp;not null;default:now()"`
}

func (SubscriptionDTO) TableName() string {
	return "subscriptions"
}

func FromEntity(entity entities.Subscription) (SubscriptionDTO, error) {
	return SubscriptionDTO{
		ID:          entity.ID,
		ServiceName: entity.ServiceName,
		Price:       entity.Price,
		UserID:      entity.UserID,
		StartDate:   entity.StartDate,
		EndDate:     entity.EndDate,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}, nil
}

func ToEntity(dto SubscriptionDTO) (entities.Subscription, error) {
	return entities.Subscription{
		ID:          dto.ID,
		ServiceName: dto.ServiceName,
		Price:       dto.Price,
		UserID:      dto.UserID,
		StartDate:   dto.StartDate,
		EndDate:     dto.EndDate,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}, nil
}

type ListRequest struct {
	UserID      uuid.UUID
	ServiceName string
	Limit       int
	Offset      int
}

type TotalCostRequest struct {
	UserID      uuid.UUID
	ServiceName string
	StartDate   time.Time
	EndDate     time.Time
}
