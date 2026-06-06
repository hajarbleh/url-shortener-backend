package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockURLCache struct {
	mock.Mock
}

func (m *MockURLCache) Get(ctx context.Context, shortCode string) (string, error) {
	args := m.Called(ctx, shortCode)
	return args.String(0), args.Error(1)
}

func (m *MockURLCache) Set(ctx context.Context, shortCode string, longURL string, ttl time.Duration) error {
	args := m.Called(ctx, shortCode, longURL, ttl)
	return args.Error(0)
}

func (m *MockURLCache) Delete(ctx context.Context, shortCode string) error {
	args := m.Called(ctx, shortCode)
	return args.Error(0)
}
