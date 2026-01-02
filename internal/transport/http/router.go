package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/kafir-coder/double-entry-ledger/internal/service"
)

// Server represents the HTTP server
type Server struct {
	router         *chi.Mux
	currencyHandler *CurrencyHandler
	accountHandler  *AccountHandler
	ledgerHandler   *LedgerHandler
}

// NewServer creates a new HTTP server
func NewServer(
	currencyService *service.CurrencyService,
	accountService *service.AccountService,
	ledgerService *service.LedgerService,
) *Server {
	s := &Server{
		router:          chi.NewRouter(),
		currencyHandler: NewCurrencyHandler(currencyService),
		accountHandler:  NewAccountHandler(accountService),
		ledgerHandler:   NewLedgerHandler(ledgerService),
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.RealIP)
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.Timeout(60 * time.Second))
	s.router.Use(middleware.SetHeader("Content-Type", "application/json"))
}

func (s *Server) setupRoutes() {
	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	s.router.Route("/api/v1", func(r chi.Router) {
		// Currency routes
		r.Route("/currencies", func(r chi.Router) {
			r.Post("/", s.currencyHandler.Create)
			r.Get("/", s.currencyHandler.List)
			r.Get("/{id}", s.currencyHandler.GetByID)
			r.Put("/{id}/deactivate", s.currencyHandler.Deactivate)
			r.Put("/{id}/activate", s.currencyHandler.Activate)
		})

		// Account routes
		r.Route("/accounts", func(r chi.Router) {
			r.Post("/", s.accountHandler.Create)
			r.Get("/", s.accountHandler.List)
			r.Get("/{id}", s.accountHandler.GetByID)
			r.Get("/{id}/entries", s.accountHandler.GetEntries)
			r.Put("/{id}", s.accountHandler.Update)
		})

		// Transaction routes
		r.Route("/transactions", func(r chi.Router) {
			r.Post("/", s.ledgerHandler.CreateTransaction)
			r.Get("/", s.ledgerHandler.ListTransactions)
			r.Get("/{id}", s.ledgerHandler.GetTransaction)
			r.Post("/{id}/reverse", s.ledgerHandler.ReverseTransaction)
		})

		// Transfer route (convenience endpoint)
		r.Post("/transfer", s.ledgerHandler.Transfer)
	})
}

// Handler returns the HTTP handler
func (s *Server) Handler() http.Handler {
	return s.router
}
