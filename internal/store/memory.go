package store

import (
	"errors"
	"sync"

	"github.com/arnoldkelly299/ecommerce-backend/internal/domain"
)

var ErrInsufficientStock = errors.New("insufficient stock")

type MemoryStore struct {
	mu       sync.Mutex
	products map[string]*domain.Product
	orders   map[string]*domain.Order
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		products: map[string]*domain.Product{
			"p1": {ID: "p1", Name: "Laptop", Stock: 5},
			"p2": {ID: "p2", Name: "Headphones", Stock: 10},
			"p3": {ID: "p3", Name: "Keyboard", Stock: 7},
		},
		orders: make(map[string]*domain.Order),
	}
}

// ListProducts returns a snapshot of products
func (m *MemoryStore) ListProducts() []domain.Product {
	m.mu.Lock()
	defer m.mu.Unlock()

	result := make([]domain.Product, 0, len(m.products))
	for _, p := range m.products {
		result = append(result, *p)
	}
	return result
}

// CreateOrder atomically checks and reserves inventory
func (m *MemoryStore) CreateOrder(order *domain.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 1. Check availability
	for _, item := range order.Items {
		p, ok := m.products[item.ProductID]
		if !ok {
			return errors.New("product not found")
		}
		if p.Stock < item.Quantity {
			return ErrInsufficientStock
		}
	}

	// 2. Reserve stock
	for _, item := range order.Items {
		m.products[item.ProductID].Stock -= item.Quantity
	}

	// 3. Save order
	m.orders[order.ID] = order

	return nil
}

func (m *MemoryStore) GetOrder(id string) (*domain.Order, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	order, ok := m.orders[id]
	return order, ok
}
