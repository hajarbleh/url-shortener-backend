package mocks

import "github.com/stretchr/testify/mock"

type MockURLFilter struct {
	mock.Mock
}

func (m *MockURLFilter) Add(shortCode string) {
	m.Called(shortCode)
}

func (m *MockURLFilter) MightExist(shortCode string) bool {
	args := m.Called(shortCode)
	return args.Bool(0)
}
