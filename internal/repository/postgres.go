package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ivantsv/PullRequestService/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateTeamWithMembers(ctx context.Context, team domain.Team) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "INSERT INTO teams (name) VALUES ($1)", team.Name)
	if err != nil {
		return domain.ErrTeamExists
	}

	for _, m := range team.Members {
		_, err := tx.Exec(ctx, `
			INSERT INTO users (id, username, team_name, is_active) 
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE 
			SET username = EXCLUDED.username, team_name = EXCLUDED.team_name, is_active = EXCLUDED.is_active`,
			m.ID, m.Username, team.Name, m.IsActive)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) GetTeam(ctx context.Context, name string) (*domain.Team, error) {
	var teamName string
	err := r.db.QueryRow(ctx, "SELECT name FROM teams WHERE name=$1", name).Scan(&teamName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTeamNotFound
		}
		return nil, err
	}
	rows, err := r.db.Query(ctx, "SELECT id, username, is_active FROM users WHERE team_name=$1", name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []domain.User{}
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.IsActive); err != nil {
			return nil, err
		}
		members = append(members, u)
	}
	return &domain.Team{Name: teamName, Members: members}, nil
}

func (r *PostgresRepository) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	var u domain.User
	err := r.db.QueryRow(ctx, "SELECT id, username, team_name, is_active FROM users WHERE id=$1", userID).
		Scan(&u.ID, &u.Username, &u.TeamName, &u.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresRepository) SetUserActive(ctx context.Context, userID string, isActive bool) error {
	cmd, err := r.db.Exec(ctx, "UPDATE users SET is_active=$1 WHERE id=$2", isActive, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *PostgresRepository) GetCandidates(ctx context.Context, teamName, authorID string) ([]string, error) {
	rows, err := r.db.Query(ctx,
		"SELECT id FROM users WHERE team_name=$1 AND is_active=true AND id != $2",
		teamName, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []string
	for rows.Next() {
		var id string
		rows.Scan(&id)
		candidates = append(candidates, id)
	}
	return candidates, nil
}

func (r *PostgresRepository) CreatePR(ctx context.Context, pr domain.PullRequest) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "INSERT INTO pull_requests (id, name, author_id, status) VALUES ($1, $2, $3, $4)",
		pr.ID, pr.Name, pr.AuthorID, pr.Status)
	if err != nil {
		return domain.ErrPRExists
	}

	for _, reviewerID := range pr.Reviewers {
		_, err := tx.Exec(ctx, "INSERT INTO pr_reviewers (pr_id, user_id) VALUES ($1, $2)", pr.ID, reviewerID)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) GetPR(ctx context.Context, prID string) (*domain.PullRequest, error) {
	pr := &domain.PullRequest{ID: prID}
	var mergedAt sql.NullTime
	err := r.db.QueryRow(ctx, "SELECT name, author_id, status, created_at, merged_at FROM pull_requests WHERE id=$1", prID).
		Scan(&pr.Name, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &mergedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrPRNotFound
		}
		return nil, err
	}
	if mergedAt.Valid {
		t := mergedAt.Time
		pr.MergedAt = &t
	}
	rows, err := r.db.Query(ctx, "SELECT user_id FROM pr_reviewers WHERE pr_id=$1", prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pr.Reviewers = []string{}
	for rows.Next() {
		var uid string
		rows.Scan(&uid)
		pr.Reviewers = append(pr.Reviewers, uid)
	}
	return pr, nil
}

func (r *PostgresRepository) MergePR(ctx context.Context, prID string) error {
	_, err := r.db.Exec(ctx, "UPDATE pull_requests SET status='MERGED', merged_at=NOW() WHERE id=$1", prID)
	return err
}

func (r *PostgresRepository) UpdateReviewer(ctx context.Context, prID, oldID, newID string) error {
	cmd, err := r.db.Exec(ctx, "UPDATE pr_reviewers SET user_id=$1 WHERE pr_id=$2 AND user_id=$3", newID, prID, oldID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrNotAssigned
	}
	return nil
}

func (r *PostgresRepository) GetUserPRs(ctx context.Context, userID string) ([]domain.PullRequestShort, error) {
	rows, err := r.db.Query(ctx, `
		SELECT pr.id, pr.name, pr.author_id, pr.status 
		FROM pull_requests pr
		JOIN pr_reviewers r ON pr.id = r.pr_id
		WHERE r.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.PullRequestShort
	for rows.Next() {
		var p domain.PullRequestShort
		if err := rows.Scan(&p.ID, &p.Name, &p.AuthorID, &p.Status); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	if res == nil {
		res = []domain.PullRequestShort{}
	}
	return res, nil
}

func (r *PostgresRepository) GetStats(ctx context.Context) (map[string]int, error) {
	stats := make(map[string]int)
	var openPRs int
	r.db.QueryRow(ctx, "SELECT COUNT(*) FROM pull_requests WHERE status='OPEN'").Scan(&openPRs)
	stats["prs_open"] = openPRs
	var activeUsers int
	r.db.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE is_active=true").Scan(&activeUsers)
	stats["users_active"] = activeUsers
	return stats, nil
}

func (r *PostgresRepository) MassDeactivateAndReassign(ctx context.Context, teamName string) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, "UPDATE users SET is_active=false WHERE team_name=$1 AND is_active=true RETURNING id", teamName)
	if err != nil {
		return 0, err
	}
	var deactivatedIDs []string
	for rows.Next() {
		var id string
		rows.Scan(&id)
		deactivatedIDs = append(deactivatedIDs, id)
	}
	rows.Close()

	if len(deactivatedIDs) == 0 {
		return 0, tx.Commit(ctx)
	}

	activeMembersRows, err := tx.Query(ctx, "SELECT id FROM users WHERE team_name=$1 AND is_active=true", teamName)
	if err != nil {
		return 0, err
	}
	var availableCandidates []string
	for activeMembersRows.Next() {
		var id string
		activeMembersRows.Scan(&id)
		availableCandidates = append(availableCandidates, id)
	}
	activeMembersRows.Close()

	query := `SELECT pr.id, pr.author_id, r.user_id FROM pull_requests pr
		JOIN pr_reviewers r ON pr.id = r.pr_id WHERE pr.status = 'OPEN' AND r.user_id = ANY($1)`
	prRows, err := tx.Query(ctx, query, deactivatedIDs)
	if err != nil {
		return 0, err
	}

	type Task struct{ PRID, AuthorID, OldUser string }
	var tasks []Task
	for prRows.Next() {
		var t Task
		prRows.Scan(&t.PRID, &t.AuthorID, &t.OldUser)
		tasks = append(tasks, t)
	}
	prRows.Close()

	reassignedCount := 0
	for _, task := range tasks {
		var candidate string
		found := false
		for _, c := range availableCandidates {
			if c != task.AuthorID {
				candidate = c
				found = true
				break
			}
		}
		if found {
			_, err := tx.Exec(ctx, "UPDATE pr_reviewers SET user_id=$1 WHERE pr_id=$2 AND user_id=$3",
				candidate, task.PRID, task.OldUser)
			if err == nil {
				reassignedCount++
			}
		}
	}
	return reassignedCount, tx.Commit(ctx)
}
