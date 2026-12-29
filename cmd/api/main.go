package main

import (
	"context"
	"log"
	"manaduitnya-go/internal/auth"
	"manaduitnya-go/internal/budget"
	"manaduitnya-go/internal/category"
	"manaduitnya-go/internal/config"
	"manaduitnya-go/internal/database"
	"manaduitnya-go/internal/mailer"
	"manaduitnya-go/internal/middleware"
	"manaduitnya-go/internal/parser"
	quickpreset "manaduitnya-go/internal/quick_preset"
	"manaduitnya-go/internal/recurring"
	"manaduitnya-go/internal/scheduler"
	"manaduitnya-go/internal/transaction"
	"manaduitnya-go/internal/user"
	"manaduitnya-go/internal/wallet"
	"manaduitnya-go/pkg/response"
	"net/http"
	"time"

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
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-API-Key"},
		ExposedHeaders:   []string{"X-Refreshed-Token"},
		AllowCredentials: true,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "API OK", nil)
	})

	mailClient := mailer.New(mailer.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFrom,
		FromName: cfg.SMTPFromName,
	})

	txSvc := transaction.NewService(db)

	categoryHandler := category.NewHandler(category.NewService(db))
	walletHandler := wallet.NewHandler(wallet.NewService(db))

	authHandler := auth.NewHandler(auth.NewService(db, auth.ServiceConfig{
		JWTSecret:      cfg.JWTSecret,
		JWTExpireHours: cfg.JWTExpireHours,
		VerifyTTL:      time.Duration(cfg.EmailVerifyTTLMinutes) * time.Minute,
	}, mailClient, &category.Service{}, &wallet.Service{}))

	userHandler := user.NewHandler(user.NewService(db))
	transactionHandler := transaction.NewHandler(txSvc)
	presetHandler := quickpreset.NewHandler(quickpreset.NewService(db, txSvc))
	parserHandler := parser.NewHandler(parser.NewService(db, txSvc))
	recurringHandler := recurring.NewHandler(recurring.NewService(db))
	budgetHandler := budget.NewHandler(budget.NewService(db))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	schedulerWorker := scheduler.NewWorker(db)
	schedulerWorker.Start(ctx)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/verify-email", authHandler.VerifyEmail)
			r.Post("/resend-verification", authHandler.ResendVerification)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthAPIKey(db))
			r.Route("/webhook", func(r chi.Router) {
				r.Post("/shortcut/preview", parserHandler.Preview)
				r.Post("/shortcut", parserHandler.Ingest)
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthJWT(db, cfg.JWTSecret, cfg.JWTExpireHours, cfg.SessionIdleHours))
			r.Post("/shortcut-key", authHandler.RegenerateShortcutKey)
			r.Route("/users", func(r chi.Router) {
				r.Get("/me", userHandler.GetProfile)
				r.Put("/me", userHandler.UpdateProfile)
				r.Put("/me/password", userHandler.ChangePassword)
			})

			r.Route("/wallets", func(r chi.Router) {
				r.Post("/create", walletHandler.Create)
				r.Get("/", walletHandler.GetAll)
				r.Patch("/{id}/update", walletHandler.Update)
				r.Get("/balance", walletHandler.GetBalance)
				r.Post("/{id}/reconcile", walletHandler.ReconcileBalance)
			})

			r.Route("/categories", func(r chi.Router) {
				r.Post("/create", categoryHandler.Create)
				r.Get("/", categoryHandler.GetAll)
				r.Patch("/{id}/update", categoryHandler.Update)
				r.Delete("/{id}/delete", categoryHandler.Delete)

				r.Route("/rules", func(r chi.Router) {
					r.Get("/", categoryHandler.GetRules)
					r.Post("/create", categoryHandler.CreateRules)
					r.Delete("/{id}/delete", categoryHandler.DeleteRules)
				})
			})

			r.Route("/transactions", func(r chi.Router) {
				r.Post("/create", transactionHandler.Create)
				r.Get("/", transactionHandler.GetAll)
				r.Patch("/{id}/update", transactionHandler.Update)
				r.Delete("/{id}/delete", transactionHandler.Delete)
			})

			r.Route("/preset", func(r chi.Router) {
				r.Post("/create", presetHandler.Create)
				r.Get("/", presetHandler.GetAll)
				r.Delete("/{id}/delete", presetHandler.Delete)
				r.Post("/{id}/execute", presetHandler.Execute)
			})

			r.Route("/recurring-schedules", func(r chi.Router) {
				r.Post("/create", recurringHandler.Create)
				r.Get("/", recurringHandler.GetAll)
				r.Patch("/{id}/update", recurringHandler.Update)
				r.Delete("{id}/delete", recurringHandler.Delete)
			})

			r.Route("/budgets", func(r chi.Router) {
				r.Get("/", budgetHandler.List)
				r.Post("/create", budgetHandler.Upsert)
			})
		})
	})

	log.Printf("Server berjalan dilocalhost http://localhost:%s\n", cfg.AppPort)
	if err := http.ListenAndServe(":"+cfg.AppPort, r); err != nil {
		log.Fatalf("Server berhenti: %v", err)
	}
}
