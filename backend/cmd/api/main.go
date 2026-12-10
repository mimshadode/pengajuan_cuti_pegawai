package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"pengajuan-cuti/backend/internal/config"
	"pengajuan-cuti/backend/internal/database"
	"pengajuan-cuti/backend/internal/handler"
	"pengajuan-cuti/backend/internal/httpapi"
	"pengajuan-cuti/backend/internal/middleware"
	"pengajuan-cuti/backend/internal/model"
	"pengajuan-cuti/backend/internal/repository"
	"pengajuan-cuti/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	employees := repository.NewEmployeeRepository(db)
	references := repository.NewReferenceRepository(db)
	leaves := repository.NewLeaveRepository(db)
	quotas := service.NewQuotaService(leaves, references)
	authHandler := handler.NewAuthHandler(employees, references, quotas, cfg.JWTSecret)
	referenceHandler := handler.NewReferenceHandler(references)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.Handle("GET /api/auth/me", middleware.AuthRequired(cfg.JWTSecret)(http.HandlerFunc(authHandler.Me)))
	mux.Handle("GET /api/opd", middleware.AuthRequired(cfg.JWTSecret)(http.HandlerFunc(referenceHandler.ListOPD)))
	mux.Handle("GET /api/jenis-cuti", middleware.AuthRequired(cfg.JWTSecret)(http.HandlerFunc(referenceHandler.ListLeaveTypes)))
	employeeHandler := handler.NewEmployeeHandler(employees, quotas)
	adminRoute := func(route http.Handler) http.Handler {
		return middleware.AuthRequired(cfg.JWTSecret)(
			middleware.RoleRequired(model.RoleAdminKepegawaian)(route),
		)
	}
	authRoute := func(route http.Handler) http.Handler {
		return middleware.AuthRequired(cfg.JWTSecret)(route)
	}
	mux.Handle("GET /api/pegawai", adminRoute(http.HandlerFunc(employeeHandler.List)))
	mux.Handle("POST /api/pegawai", adminRoute(http.HandlerFunc(employeeHandler.Create)))
	mux.Handle("GET /api/pegawai/{id}", adminRoute(http.HandlerFunc(employeeHandler.Get)))
	mux.Handle("PUT /api/pegawai/{id}", adminRoute(http.HandlerFunc(employeeHandler.Update)))
	mux.Handle("DELETE /api/pegawai/{id}", adminRoute(http.HandlerFunc(employeeHandler.Delete)))
	leaveHandler := handler.NewLeaveHandler(db, leaves, employees, references, quotas, cfg.UploadDir)
	mux.Handle("GET /api/cuti", authRoute(http.HandlerFunc(leaveHandler.List)))
	mux.Handle("POST /api/cuti", authRoute(http.HandlerFunc(leaveHandler.Create)))
	mux.Handle("GET /api/cuti/{id}", authRoute(http.HandlerFunc(leaveHandler.Get)))
	mux.Handle("PUT /api/cuti/{id}", authRoute(http.HandlerFunc(leaveHandler.Update)))
	mux.Handle("DELETE /api/cuti/{id}", adminRoute(http.HandlerFunc(leaveHandler.Delete)))
	mux.Handle("GET /api/cuti/{id}/lampiran", authRoute(http.HandlerFunc(leaveHandler.Attachment)))
	mux.Handle("PATCH /api/cuti/{id}/verifikasi", adminRoute(http.HandlerFunc(leaveHandler.Verify)))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			log.Printf("health check database: %v", err)
			if writeErr := httpapi.WriteJSON(w, http.StatusServiceUnavailable, "Database unavailable", nil, nil); writeErr != nil {
				log.Printf("write health response: %v", writeErr)
			}
			return
		}
		if err := httpapi.WriteJSON(w, http.StatusOK, "OK", map[string]string{"status": "ok"}, nil); err != nil {
			log.Printf("write health response: %v", err)
		}
	})

	server := &http.Server{
		Addr:    cfg.ServerAddr,
		Handler: middleware.CORS(cfg.CORSOrigin)(mux),
	}

	log.Printf("backend listening on %s", cfg.ServerAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
