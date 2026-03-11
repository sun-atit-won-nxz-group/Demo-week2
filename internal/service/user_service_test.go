package service_test

import (
	"demo-week2/internal/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type StubUserRepo struct{}

func (s StubUserRepo) GetUser(id int) string {
	return "John"
}

func TestGetUsername(t *testing.T) {
	repo := StubUserRepo{}
	service := service.NewUserService(repo)

	result := service.GetUsername(1)
	if result != "John" {
		t.Errorf("expected: %v, got: %v", "Bob", result)
	}
}

type MockUserRepo struct {
	mock.Mock
}

func (m *MockUserRepo) GetUser(id int) string {
	args := m.Called(id)
	return args.String(0)
}

func TestGetUsernameWithMock(t *testing.T) {
	repo := new(MockUserRepo)

	repo.On("GetUser", 1).Return("mock-user")

	s := service.NewUserService(repo)

	result := s.GetUsername(1)

	assert.Equal(t, "mock-user", result)

	repo.AssertExpectations(t)
}
