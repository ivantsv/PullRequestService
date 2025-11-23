package service

import (
	"context"
	"math/rand"
	"time"

	"github.com/ivantsv/PullRequestService/internal/domain"
)

type Repository interface {
	CreateTeamWithMembers(ctx context.Context, team domain.Team) error
	GetTeam(ctx context.Context, name string) (*domain.Team, error)
	GetUser(ctx context.Context, userID string) (*domain.User, error)
	SetUserActive(ctx context.Context, userID string, isActive bool) error

	GetCandidates(ctx context.Context, teamName, authorID string) ([]string, error)
	CreatePR(ctx context.Context, pr domain.PullRequest) error
	GetPR(ctx context.Context, prID string) (*domain.PullRequest, error)
	MergePR(ctx context.Context, prID string) error
	UpdateReviewer(ctx context.Context, prID, oldID, newID string) error
	GetUserPRs(ctx context.Context, userID string) ([]domain.PullRequestShort, error)
	GetStats(ctx context.Context) (map[string]int, error)
	MassDeactivateAndReassign(ctx context.Context, teamName string) (int, error)
}

type Service struct {
	repo Repository
	rnd  *rand.Rand
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		rnd:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *Service) CreateTeam(ctx context.Context, team domain.Team) error {
	return s.repo.CreateTeamWithMembers(ctx, team)
}

func (s *Service) GetTeam(ctx context.Context, name string) (*domain.Team, error) {
	return s.repo.GetTeam(ctx, name)
}

func (s *Service) SetUserActive(ctx context.Context, userID string, active bool) (*domain.User, error) {
	if err := s.repo.SetUserActive(ctx, userID, active); err != nil {
		return nil, err
	}
	return s.repo.GetUser(ctx, userID)
}

func (s *Service) CreatePR(ctx context.Context, req domain.PullRequest) (*domain.PullRequest, error) {
	author, err := s.repo.GetUser(ctx, req.AuthorID)
	if err != nil {
		return nil, err
	}

	candidates, err := s.repo.GetCandidates(ctx, author.TeamName, author.ID)
	if err != nil {
		return nil, err
	}

	s.rnd.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })

	limit := 2
	if len(candidates) < limit {
		limit = len(candidates)
	}

	req.Reviewers = candidates[:limit]
	req.Status = "OPEN"

	if err := s.repo.CreatePR(ctx, req); err != nil {
		return nil, err
	}

	return s.repo.GetPR(ctx, req.ID)
}

func (s *Service) MergePR(ctx context.Context, prID string) (*domain.PullRequest, error) {
	if _, err := s.repo.GetPR(ctx, prID); err != nil {
		return nil, err
	}
	if err := s.repo.MergePR(ctx, prID); err != nil {
		return nil, err
	}
	return s.repo.GetPR(ctx, prID)
}

func (s *Service) ReassignReviewer(ctx context.Context, prID, oldUserID string) (*domain.PullRequest, string, error) {
	pr, err := s.repo.GetPR(ctx, prID)
	if err != nil {
		return nil, "", err
	}

	if pr.Status == "MERGED" {
		return nil, "", domain.ErrPRMerged
	}

	isAssigned := false
	for _, id := range pr.Reviewers {
		if id == oldUserID {
			isAssigned = true
			break
		}
	}
	if !isAssigned {
		return nil, "", domain.ErrNotAssigned
	}

	oldUser, err := s.repo.GetUser(ctx, oldUserID)
	if err != nil {
		return nil, "", err
	}

	candidates, err := s.repo.GetCandidates(ctx, oldUser.TeamName, pr.AuthorID)
	if err != nil {
		return nil, "", err
	}

	currentReviewersMap := make(map[string]bool)
	for _, r := range pr.Reviewers {
		currentReviewersMap[r] = true
	}

	var filtered []string
	for _, c := range candidates {
		if !currentReviewersMap[c] {
			filtered = append(filtered, c)
		}
	}

	if len(filtered) == 0 {
		return nil, "", domain.ErrNoCandidate
	}

	newReviewerID := filtered[s.rnd.Intn(len(filtered))]

	if err := s.repo.UpdateReviewer(ctx, prID, oldUserID, newReviewerID); err != nil {
		return nil, "", err
	}

	updatedPR, err := s.repo.GetPR(ctx, prID)
	return updatedPR, newReviewerID, err
}

func (s *Service) GetReviewerPRs(ctx context.Context, userID string) ([]domain.PullRequestShort, error) {
	return s.repo.GetUserPRs(ctx, userID)
}

func (s *Service) GetStats(ctx context.Context) (map[string]int, error) {
	return s.repo.GetStats(ctx)
}

func (s *Service) MassDeactivate(ctx context.Context, teamName string) (int, error) {
	if _, err := s.repo.GetTeam(ctx, teamName); err != nil {
		return 0, err
	}
	return s.repo.MassDeactivateAndReassign(ctx, teamName)
}
