package storage

import (
	"errors"
	"sort"
	"sync"

	"github.com/example/grpc-coffeeshop/internal/domain"
)

var ErrNotFound = errors.New("not found")

// Memstore is a threatsafe in-memory store for demo purpose
type MemStore struct {
	mu     sync.RWMutex
	orders map[string]domain.Order
}

func NewMemStore() *MemStore {
	return &MemStore{
		orders: map[string]domain.Order{},
	}
}

func (s *MemStore) Insert(o domain.Order) domain.Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders[o.ID] = o
	return o
}

func (s *MemStore) Get(id string) (domain.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.orders[id]
	if !ok {
		return domain.Order{}, ErrNotFound
	}
	return o, nil
}

func (s *MemStore) UpdateStatus(id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	if !ok {
		return ErrNotFound
	}
	o.Status = status
	s.orders[id] = o
	return nil
}

func (s *MemStore) List(limit int) []domain.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	arr := make([]domain.Order, 0, len(s.orders))
	for _, o := range s.orders {
		arr = append(arr, o)
	}
	sort.Slice(arr, func(i, j int) bool { return arr[i].CreatedUnix > arr[j].CreatedUnix })
	if limit <= 0 || limit > len(arr) {
		limit = len(arr)
	}
	return arr[:limit]
}
