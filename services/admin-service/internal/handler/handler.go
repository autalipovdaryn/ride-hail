package handler

import (
	"context"
	"log/slog"
	"net/http"

	"admin-service/internal/models"
)

type UserService interface {
	RegisterUser(ctx context.Context, email, role, password string) (string, string, error)
	LoginUser(ctx context.Context, email, password string) (string, string, error)
	CheckToken(tokenStr string) (string, models.UserRole, error)
}

type overviewService interface {
	GetOverview(ctx context.Context) (*models.OverviewResponse, error)
}

type activeRidesService interface {
	GetActiveRides(
		ctx context.Context,
		page, pageSize int,
	) (*models.ActiveRidesResponse, error)
}

type Handler struct {
	Addr        string
	userService UserService
	overviewSrv overviewService
	service     activeRidesService
	log         *slog.Logger
}

func New(addr string, userService UserService, overviewSrv overviewService, service activeRidesService, log *slog.Logger) *Handler {
	return &Handler{
		Addr:        addr,
		userService: userService,
		overviewSrv: overviewSrv,
		service:     service,
		log:         log,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()
	// auth
	mux.Handle("/admin/users/rigister", h.Recovery(h.LogRequest(http.HandlerFunc(h.Register))))
	mux.Handle("/admin/users/login", h.Recovery(h.LogRequest(http.HandlerFunc(h.Login))))

	// overview
	mux.Handle("GET /admin/overview", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.GetOverview)))))

	mux.Handle("GET /admin/rides/active", h.Recovery(h.LogRequest(h.CheckToken(http.HandlerFunc(h.GetActiveRides)))))

	return mux
}
