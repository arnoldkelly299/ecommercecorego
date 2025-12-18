package service

import (
	"context"
	"errors"
	"time"

	"github.com/arnoldkelly299/ecommerce-backend/internal/domain"
	"github.com/arnoldkelly299/ecommerce-backend/internal/store"
)

var ErrEmptyOrder = errors.New("order has no items")

type OrderService struct {
	store *store.MemoryStore
}

func NewOrderService(store *store.MemoryStore) *OrderService {
	return &OrderService{store: store}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	items []domain.OrderItem,
) (*domain.Order, error) {

	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}

	order := &domain.Order{
		ID:        generateOrderID(),
		Items:     items,
		CreatedAt: time.Now(),
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if err := s.store.CreateOrder(order); err != nil {
		return nil, err
	}

	return order, nil
}

func generateOrderID() string {
	return time.Now().Format("20060102150405.000000000")
}
