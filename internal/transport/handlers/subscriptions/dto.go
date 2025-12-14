package subscriptions

import (
	"subscription-service/internal/entities"
	"time"

	"github.com/google/uuid"
)

type SubscriptionRequest struct {
	ServiceName string    `json:"service_name,omitempty" validate:"required"`
	Price       int       `json:"price,omitempty" validate:"required,min=1"`
	UserID      uuid.UUID `json:"user_id,omitempty" validate:"required"`
	StartDate   string    `json:"start_date,omitempty" validate:"required"`
	EndDate     string    `json:"end_date,omitempty"`
}

type ListSubscriptionsRequest struct {
	UserID      uuid.UUID `query:"user_id"`
	ServiceName string    `query:"service_name"`
	Limit       int       `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset      int       `query:"offset" validate:"omitempty,min=0"`
}

type TotalCostRequest struct {
	UserID      uuid.UUID `query:"user_id"`
	ServiceName string    `query:"service_name"`
	StartDate   string    `query:"start_date" validate:"required"`
	EndDate     string    `query:"end_date" validate:"required"`
}

type SubscriptionResponse struct {
	ID          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListSubscriptionsResponse struct {
	Subscriptions []SubscriptionResponse `json:"subscriptions"`
	Total         int                    `json:"total"`
	Limit         int                    `json:"limit"`
	Offset        int                    `json:"offset"`
}

type TotalCostResponse struct {
	TotalCost int `json:"total_cost"`
}

func requestToEntity(request SubscriptionRequest, subscription entities.Subscription) (entities.Subscription, error) {
	startDate, err := time.Parse("01-2006", request.StartDate)
	if err != nil {
		return subscription, err
	}

	var endDate *time.Time
	if request.EndDate != "" {
		parsed, err := time.Parse("01-2006", request.EndDate)
		if err != nil {
			return subscription, err
		}
		endDate = &parsed
	}

	subscription.ServiceName = request.ServiceName
	subscription.Price = request.Price
	subscription.UserID = request.UserID
	subscription.StartDate = startDate
	subscription.EndDate = endDate

	return subscription, nil
}

func updateEntityFromRequest(request SubscriptionRequest, subscription entities.Subscription) (entities.Subscription, error) {
	if request.ServiceName != "" {
		subscription.ServiceName = request.ServiceName
	}
	if request.Price > 0 {
		subscription.Price = request.Price
	}
	if request.StartDate != "" {
		startDate, err := time.Parse("01-2006", request.StartDate)
		if err != nil {
			return subscription, err
		}
		subscription.StartDate = startDate
	}
	if request.EndDate != "" {
		endDate, err := time.Parse("01-2006", request.EndDate)
		if err != nil {
			return subscription, err
		}
		subscription.EndDate = &endDate
	}

	return subscription, nil
}

func entityToResponse(entity entities.Subscription) SubscriptionResponse {
	response := SubscriptionResponse{
		ID:          entity.ID,
		ServiceName: entity.ServiceName,
		Price:       entity.Price,
		UserID:      entity.UserID,
		StartDate:   entity.StartDate.Format("01-2006"),
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}

	if entity.EndDate != nil {
		response.EndDate = entity.EndDate.Format("01-2006")
	}

	return response
}
