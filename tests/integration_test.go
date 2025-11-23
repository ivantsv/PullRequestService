package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/ivantsv/PullRequestService/internal/domain"
	"github.com/ivantsv/PullRequestService/internal/handler"
	"github.com/ivantsv/PullRequestService/internal/repository"
	"github.com/ivantsv/PullRequestService/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupTestDB(ctx context.Context) (*pgxpool.Pool, func(), error) {
	pgContainer, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
	)
	if err != nil {
		return nil, nil, err
	}

	connStr, _ := pgContainer.ConnectionString(ctx, "sslmode=disable")
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, nil, err
	}

	sql, _ := os.ReadFile("../migrations/001_init.sql")
	pool.Exec(ctx, string(sql))

	cleanup := func() {
		pool.Close()
		pgContainer.Terminate(ctx)
	}
	return pool, cleanup, nil
}

func TestE2E(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()
	db, cleanup, err := setupTestDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	repo := repository.NewPostgresRepository(db)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)
	r := gin.Default()
	h.RegisterRoutes(r)

	t.Run("Create Team", func(t *testing.T) {
		body := `{"team_name":"gophers","members":[{"user_id":"u1","username":"A","is_active":true},{"user_id":"u2","username":"B","is_active":true},{"user_id":"u3","username":"C","is_active":true}]}`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/team/add", bytes.NewBufferString(body))
		r.ServeHTTP(w, req)
		assert.Equal(t, 201, w.Code)
	})

	t.Run("Create PR", func(t *testing.T) {
		body := `{"pull_request_id":"pr1","pull_request_name":"Fix","author_id":"u1"}`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/pullRequest/create", bytes.NewBufferString(body))
		r.ServeHTTP(w, req)
		assert.Equal(t, 201, w.Code)

		var resp struct {
			PR domain.PullRequest `json:"pr"`
		}
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Len(t, resp.PR.Reviewers, 2)
		assert.NotContains(t, resp.PR.Reviewers, "u1")
	})

	t.Run("Merge PR", func(t *testing.T) {
		body := `{"pull_request_id":"pr1"}`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/pullRequest/merge", bytes.NewBufferString(body))
		r.ServeHTTP(w, req)
		assert.Equal(t, 200, w.Code)
	})
}
