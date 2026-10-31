package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"golang.org/x/crypto/bcrypt"

	"github.com/helloworld2346/qr-asset-go/internal/account"
	"github.com/helloworld2346/qr-asset-go/internal/asset"
	"github.com/helloworld2346/qr-asset-go/internal/audit"
	"github.com/helloworld2346/qr-asset-go/internal/auth"
	"github.com/helloworld2346/qr-asset-go/internal/catalog"
	"github.com/helloworld2346/qr-asset-go/internal/department"
	"github.com/helloworld2346/qr-asset-go/internal/inventory"
	"github.com/helloworld2346/qr-asset-go/internal/platform/config"
	"github.com/helloworld2346/qr-asset-go/internal/platform/db"
	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
	"github.com/helloworld2346/qr-asset-go/internal/platform/logger"
	"github.com/helloworld2346/qr-asset-go/internal/print"
	"github.com/helloworld2346/qr-asset-go/internal/qr"
	"github.com/helloworld2346/qr-asset-go/internal/scan"
	"github.com/helloworld2346/qr-asset-go/internal/stats"
	"github.com/helloworld2346/qr-asset-go/internal/web"
)

func main() {
	seedAdmin := flag.Bool("seed-admin", false, "create initial admin user from SEED_ADMIN_PASSWORD")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	log := logger.New(cfg.AppEnv)

	pool, err := db.Connect(cfg.DBDSN)
	if err != nil {
		log.Error("db connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	q := dbgen.New(pool)

	auditCtx, auditCancel := context.WithCancel(context.Background())
	defer auditCancel()
	auditRec := audit.NewRecorder(q, log)
	auditRec.Start(auditCtx)

	if err := seedAdminUser(q, cfg.SeedAdminPassword, log); err != nil {
		log.Warn("seed admin skipped", "err", err)
	}
	_ = seedAdmin

	issuer := httpkit.NewJWTIssuer(cfg.JWTSignerKey, cfg.AccessTTLMinutes, cfg.RefreshTTLHours)
	authSvc := auth.NewService(q, issuer, auditRec)
	acctSvc := account.NewService(q, auditRec)
	auditHandler := audit.NewHandler(audit.NewService(q))

	r := chi.NewRouter()
	r.Use(httpkit.RequestLogger(log))
	r.Use(httpkit.Recover(log))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.CORSOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.PingContext(ctx); err != nil {
			http.Error(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ready"))
	})

	authHandler := auth.NewHandler(authSvc)
	acctHandler := account.NewHandler(acctSvc)
	deptHandler := department.NewHandler(department.NewService(q))
	catHandler := catalog.NewHandler(catalog.NewService(q, auditRec))
	assetHandler := asset.NewHandler(asset.NewService(pool, q, auditRec))
	scanHandler := scan.NewHandler(q)
	qrHandler := qr.NewHandler(q, cfg.PublicBaseURL, cfg.QRPayload)
	printHandler := print.NewHandler(print.NewService(q, auditRec, cfg.PublicBaseURL, cfg.QRPayload))
	invHandler := inventory.NewHandler(inventory.NewService(q, auditRec))
	statsHandler := stats.NewHandler(stats.NewService(q))

	scanHandler.Register(r)

	r.Route("/api/v1", func(r chi.Router) {
		authHandler.RegisterPublic(r)

		r.Group(func(r chi.Router) {
			r.Use(httpkit.AuthMiddleware(issuer, authSvc.IsTokenInvalidated))

			authHandler.RegisterProtected(r)
			acctHandler.RegisterUser(r)
			assetHandler.RegisterRead(r)
			catHandler.RegisterRead(r)
			qrHandler.Register(r)
			printHandler.Register(r)
			invHandler.Register(r)
			statsHandler.Register(r)

			r.Group(func(r chi.Router) {
				r.Use(httpkit.RequireAnyRole("admin", "editor"))
				assetHandler.RegisterWrite(r)
			})
			r.Group(func(r chi.Router) {
				r.Use(httpkit.RequireRole("admin"))
				acctHandler.RegisterAdmin(r)
				deptHandler.RegisterAdmin(r)
				catHandler.RegisterAdmin(r)
				auditHandler.RegisterAdmin(r)
			})
		})
		web.Register(r)
	})

	serveSPA(r)

	addr := ":" + cfg.AppPort
	log.Info("listening", "addr", addr, "env", cfg.AppEnv)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("server", "err", err)
		os.Exit(1)
	}
}

func seedAdminUser(q dbgen.Querier, password string, log *slog.Logger) error {
	ctx := context.Background()
	if _, err := q.GetUserByUsername(ctx, "admin"); err == nil {
		log.Info("admin already exists, skipping")
		return nil
	}
	if len(password) < 8 {
		return fmt.Errorf("SEED_ADMIN_PASSWORD must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return err
	}
	if err := q.CreateUser(ctx, dbgen.CreateUserParams{
		ID:           httpkit.NewULID(),
		Username:     "admin",
		FullName:     "Quản trị viên",
		PasswordHash: string(hash),
		Role:         dbgen.UsersRoleAdmin,
	}); err != nil {
		return err
	}
	log.Info("admin user created")
	return nil
}
