package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"geofence/internal/alert"
	"geofence/internal/config"
	"geofence/internal/db"
	"geofence/internal/geofence"
	"geofence/internal/httpx"
	"geofence/internal/location"
	"geofence/internal/ratelimit"
	"geofence/internal/vehicle"
	"geofence/internal/violation"
	"geofence/internal/ws"
	"geofence/migrations"
)

type healthResponse struct {
	httpx.Meta
	Status string `json:"status"`
}

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		return err
	}

	hub := ws.NewHub(cfg.AllowedOrigins)
	limiter := ratelimit.New(cfg.RateLimitRPS, cfg.RateLimitBurst)
	go limiter.Cleanup(ctx, time.Minute, 10*time.Minute)

	geofences := geofence.NewHandler(geofence.NewStore(pool))
	vehicles := vehicle.NewHandler(vehicle.NewStore(pool))
	locations := location.NewHandler(location.NewService(pool, hub), limiter)
	alerts := alert.NewHandler(pool)
	violations := violation.NewHandler(pool)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.Wrap(func(r *http.Request) (int, httpx.Timed, error) {
		if err := pool.Ping(r.Context()); err != nil {
			return 0, nil, err
		}
		return http.StatusOK, &healthResponse{Status: "ok"}, nil
	}))
	mux.HandleFunc("POST /geofences", httpx.Wrap(geofences.Create))
	mux.HandleFunc("GET /geofences", httpx.Wrap(geofences.List))
	mux.HandleFunc("POST /vehicles", httpx.Wrap(vehicles.Create))
	mux.HandleFunc("GET /vehicles", httpx.Wrap(vehicles.List))
	mux.HandleFunc("POST /vehicles/location", httpx.Wrap(locations.Update))
	mux.HandleFunc("GET /vehicles/location/{vehicle_id}", httpx.Wrap(locations.Get))
	mux.HandleFunc("POST /alerts/configure", httpx.Wrap(alerts.Configure))
	mux.HandleFunc("GET /alerts", httpx.Wrap(alerts.List))
	mux.HandleFunc("GET /violations/history", httpx.Wrap(violations.History))
	mux.HandleFunc("GET /ws/alerts", hub.ServeWS)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.CORS(cfg.AllowedOrigins)(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
	return nil
}
