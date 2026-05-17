package storage

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrNotFound = errors.New("short url not found")

type ShortURL struct {
	URL       string
	Code      string
	Count     int
	TimeStamp time.Time
}

type MemoryStore struct {
	mu   sync.RWMutex
	urls map[string]ShortURL
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls: map[string]ShortURL{},
	}
}

func (m *MemoryStore) Save(ctx context.Context, su *ShortURL) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.urls[su.Code] = *su
	return nil
}

func (m *MemoryStore) Get(ctx context.Context, code string) (*ShortURL, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	data, ok := m.urls[code]
	if !ok {
		return &ShortURL{}, ErrNotFound
	}
	return &data, nil
}

func (m *MemoryStore) IncrementClicks(ctx context.Context, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	su, ok := m.urls[code]
	if !ok {
		return ErrNotFound
	}
	su.Count++
	return nil
}

func (m *MemoryStore) Delete(ctx context.Context, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.urls[code]
	if !ok {
		return ErrNotFound
	}
	delete(m.urls, code)
	return nil
}
