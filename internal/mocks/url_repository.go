package mocks

import (
	"context"

	"github.com/john-peter/url-shortener-backend/internal/model"
	"github.com/john-peter/url-shortener-backend/internal/repository"
	"github.com/stretchr/testify/mock"
)

type MockURLRepository struct {
	mock.Mock
}

func (m *MockURLRepository) Create(ctx context.Context, url *model.URL) error {
	args := m.Called(ctx, url)
	return args.Error(0)
}

func (m *MockURLRepository) UpdateShortCode(ctx context.Context, id uint, shortCode string) error {
	args := m.Called(ctx, id, shortCode)
	return args.Error(0)
}

func (m *MockURLRepository) ExistsByShortCode(ctx context.Context, shortCode string) (bool, error) {
	args := m.Called(ctx, shortCode)
	return args.Bool(0), args.Error(1)
}

func (m *MockURLRepository) FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	args := m.Called(ctx, shortCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.URL), args.Error(1)
}

func (m *MockURLRepository) DeleteByShortCode(ctx context.Context, shortCode string) error {
	args := m.Called(ctx, shortCode)
	return args.Error(0)
}

func (m *MockURLRepository) FindAllShortCodes(ctx context.Context) ([]string, error) {
	args := m.Called(ctx)
	return args.Get(0).([]string), args.Error(1)
}

// Transact executes fn with itself as the tx repo so inner Create/UpdateShortCode
// expectations set on this mock are honoured inside the transaction.
func (m *MockURLRepository) Transact(ctx context.Context, fn func(tx repository.URLRepository) error) error {
	m.Called(ctx, fn)
	return fn(m)
}
