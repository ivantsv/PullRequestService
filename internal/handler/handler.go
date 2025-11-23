package handler

import (
	"errors"
	"net/http"

	"github.com/ivantsv/PullRequestService/internal/domain"
	"github.com/ivantsv/PullRequestService/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.POST("/team/add", h.addTeam)
	r.GET("/team/get", h.getTeam)
	r.POST("/users/setIsActive", h.setUserActive)
	r.POST("/pullRequest/create", h.createPR)
	r.POST("/pullRequest/merge", h.mergePR)
	r.POST("/pullRequest/reassign", h.reassign)
	r.GET("/users/getReview", h.getReview)

	r.GET("/stats", h.getStats)
	r.POST("/team/massDeactivate", h.massDeactivate)
}

func errResponse(c *gin.Context, code string, msg string, status int) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}

func handleDomainError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrTeamExists), errors.Is(err, domain.ErrPRExists), errors.Is(err, domain.ErrPRMerged), errors.Is(err, domain.ErrNotAssigned), errors.Is(err, domain.ErrNoCandidate):
		errResponse(c, "CONFLICT", err.Error(), http.StatusConflict)
	case errors.Is(err, domain.ErrTeamNotFound), errors.Is(err, domain.ErrUserNotFound), errors.Is(err, domain.ErrPRNotFound):
		errResponse(c, "NOT_FOUND", err.Error(), http.StatusNotFound)
	default:
		errResponse(c, "INTERNAL", err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) addTeam(c *gin.Context) {
	var req domain.Team
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.CreateTeam(c.Request.Context(), req); err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(201, gin.H{"team": req})
}

func (h *Handler) getTeam(c *gin.Context) {
	team, err := h.svc.GetTeam(c.Request.Context(), c.Query("team_name"))
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(200, team)
}

func (h *Handler) setUserActive(c *gin.Context) {
	var req struct {
		UserID   string `json:"user_id"`
		IsActive *bool  `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.IsActive == nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	user, err := h.svc.SetUserActive(c.Request.Context(), req.UserID, *req.IsActive)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"user": user})
}

func (h *Handler) createPR(c *gin.Context) {
	var req domain.PullRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	pr, err := h.svc.CreatePR(c.Request.Context(), req)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(201, gin.H{"pr": pr})
}

func (h *Handler) mergePR(c *gin.Context) {
	var req struct {
		ID string `json:"pull_request_id"`
	}
	c.ShouldBindJSON(&req)
	pr, err := h.svc.MergePR(c.Request.Context(), req.ID)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"pr": pr})
}

func (h *Handler) reassign(c *gin.Context) {
	var req struct {
		PRID      string `json:"pull_request_id"`
		OldUserID string `json:"old_user_id"`
	}
	c.ShouldBindJSON(&req)
	pr, newID, err := h.svc.ReassignReviewer(c.Request.Context(), req.PRID, req.OldUserID)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"pr": pr, "replaced_by": newID})
}

func (h *Handler) getReview(c *gin.Context) {
	userID := c.Query("user_id")
	prs, err := h.svc.GetReviewerPRs(c.Request.Context(), userID)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"user_id": userID, "pull_requests": prs})
}

func (h *Handler) getStats(c *gin.Context) {
	stats, err := h.svc.GetStats(c.Request.Context())
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(200, stats)
}

func (h *Handler) massDeactivate(c *gin.Context) {
	var req struct {
		Team string `json:"team_name"`
	}
	c.ShouldBindJSON(&req)
	count, err := h.svc.MassDeactivate(c.Request.Context(), req.Team)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	c.JSON(200, gin.H{"reassigned_prs": count})
}
