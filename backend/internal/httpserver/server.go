package httpserver

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/edwinmalihu/license-generator/backend/internal/config"
	"github.com/edwinmalihu/license-generator/backend/internal/modules/auth"
	"github.com/edwinmalihu/license-generator/backend/internal/modules/generator"
	"github.com/edwinmalihu/license-generator/backend/internal/modules/monitor"
	"github.com/edwinmalihu/license-generator/backend/internal/modules/validator"
)

func New(db *sql.DB, cfg *config.Config) *http.Server {
	mux := http.NewServeMux()

	authHandler := auth.NewHandler(db, cfg)
	genHandler := generator.NewHandler(db)
	valHandler := validator.NewHandler(db, cfg)
	monHandler := monitor.NewHandler(db)

	mux.HandleFunc("POST /api/admin/login", authHandler.Login)

	mux.HandleFunc("POST /api/validate", valHandler.Validate)
	mux.HandleFunc("POST /api/activate", valHandler.Activate)
	mux.HandleFunc("POST /api/trial", valHandler.Trial)
	mux.HandleFunc("GET /api/status", valHandler.Status)

	adminMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return auth.AuthMiddleware(cfg, next)
	}

	mux.HandleFunc("GET /api/admin/me", adminMiddleware(authHandler.Me))
	mux.HandleFunc("GET /api/admin/licenses", adminMiddleware(genHandler.List))
	mux.HandleFunc("GET /api/admin/licenses/{id}", adminMiddleware(genHandler.GetByID))
	mux.HandleFunc("POST /api/admin/licenses/generate", adminMiddleware(genHandler.Generate))
	mux.HandleFunc("GET /api/admin/history", adminMiddleware(monHandler.History))
	mux.HandleFunc("GET /api/admin/dashboard", adminMiddleware(monHandler.Dashboard))

	handler := corsMiddleware(mux)

	return &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: handler,
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func Start(db *sql.DB, cfg *config.Config) {
	srv := New(db, cfg)
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
