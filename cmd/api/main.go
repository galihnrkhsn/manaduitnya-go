package main

import (
	"log"
	"manaduitnya-go/internal/config"
	"manaduitnya-go/internal/database"
	"manaduitnya-go/internal/middleware"
	"manaduitnya-go/internal/user"
	"manaduitnya-go/pkg/response"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()
	db, err := database.NewPostgres(cfg.DBUrl)
	if err != nil {
		log.Fatalf("Fatal DB: %v", err)
	}
	defer db.Close()
	log.Println("Berhasil Tersambung")

	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "https://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "API OK", nil)
	})

	userHandler := user.NewHandler(user.NewService(db, cfg.JWTSecret, cfg.JWTExpireHours))

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", userHandler.Register)
			r.Post("/login", userHandler.Login)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthJWT(cfg.JWTSecret))
			r.Get("/users/me", userHandler.GetProfile)
			r.Put("/users/me", userHandler.UpdateProfile)
			r.Put("/users/me/password", userHandler.ChangePassword)
			r.Post("/users/me/shortcut-key", userHandler.RegenerateShortcutKey)
		})
	})

	log.Printf("Server berjalan dilocalhost http://localhost:%s\n", cfg.AppPort)
	if err := http.ListenAndServe(":"+cfg.AppPort, r); err != nil {
		log.Fatalf("Server berhenti: %v", err)
	}
}
