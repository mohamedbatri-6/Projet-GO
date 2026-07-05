package handlers

import (
	"net/http"

	"support-ticket-api-go/internal/config"

	"go.mongodb.org/mongo-driver/mongo"
)

type App struct {
	Config   config.Config
	Users    *mongo.Collection
	Tickets  *mongo.Collection
	Comments *mongo.Collection
	Limiter  *LoginLimiter
}

func NewApp(cfg config.Config, db *mongo.Database) *App {
	return &App{
		Config:   cfg,
		Users:    db.Collection("users"),
		Tickets:  db.Collection("tickets"),
		Comments: db.Collection("comments"),
		Limiter:  NewLoginLimiter(5),
	}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.Home)
	mux.HandleFunc("/api/auth/register", a.Register)
	mux.HandleFunc("/api/auth/login", a.Login)
	mux.HandleFunc("/api/auth/logout", a.Logout)
	mux.HandleFunc("/api/users", a.UsersIndex)
	mux.HandleFunc("/api/users/", a.UsersRoute)
	mux.HandleFunc("/api/tickets", a.TicketsIndex)
	mux.HandleFunc("/api/tickets/", a.TicketsRoute)
	mux.HandleFunc("/api/admin/stats", a.AdminStats)
	return a.securityHeaders(a.cors(a.log(mux)))
}

func (a *App) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		errorJSON(w, http.StatusNotFound, "Not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"name":     "Support Ticket API",
		"version":  "secure-go",
		"nodeEnv":  a.Config.NodeEnv,
		"database": "configured",
	})
}
