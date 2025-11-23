package service

import (
	"context"
	"testing"

	"github.com/ivantsv/PullRequestService/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateTeamWithMembers(ctx context.Context, t domain.Team) error { return nil }
func (m *MockRepository) GetTeam(ctx context.Context, n string) (*domain.Team, error) {
	return nil, nil
}
func (m *MockRepository) SetUserActive(ctx context.Context, u string, a bool) error { return nil }
func (m *MockRepository) MergePR(ctx context.Context, id string) error              { return nil }
func (m *MockRepository) UpdateReviewer(ctx context.Context, p, o, n string) error  { return nil }
func (m *MockRepository) GetUserPRs(ctx context.Context, u string) ([]domain.PullRequestShort, error) {
	return nil, nil
}
func (m *MockRepository) GetStats(ctx context.Context) (map[string]int, error) { return nil, nil }
func (m *MockRepository) MassDeactivateAndReassign(ctx context.Context, t string) (int, error) {
	return 0, nil
}

func (m *MockRepository) GetUser(ctx context.Context, id string) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *MockRepository) GetCandidates(ctx context.Context, team, author string) ([]string, error) {
	args := m.Called(ctx, team, author)
	return args.Get(0).([]string), args.Error(1)
}
func (m *MockRepository) CreatePR(ctx context.Context, pr domain.PullRequest) error {
	args := m.Called(ctx, pr)
	return args.Error(0)
}
func (m *MockRepository) GetPR(ctx context.Context, id string) (*domain.PullRequest, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PullRequest), args.Error(1)
}

func TestCreatePR_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	author := &domain.User{ID: "u1", TeamName: "backend", IsActive: true}
	candidates := []string{"u2", "u3", "u4"}

	mockRepo.On("GetUser", ctx, "u1").Return(author, nil)
	mockRepo.On("GetCandidates", ctx, "backend", "u1").Return(candidates, nil)
	mockRepo.On("CreatePR", ctx, mock.MatchedBy(func(pr domain.PullRequest) bool {
		return len(pr.Reviewers) == 2 && pr.Status == "OPEN"
	})).Return(nil)

	mockRepo.On("GetPR", ctx, "pr-1").Return(&domain.PullRequest{ID: "pr-1", Status: "OPEN"}, nil)

	req := domain.PullRequest{ID: "pr-1", Name: "Test", AuthorID: "u1"}
	res, err := svc.CreatePR(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	mockRepo.AssertExpectations(t)
}
