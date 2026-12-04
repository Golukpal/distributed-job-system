package router

import (
    "github.com/gofiber/fiber/v2"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/Golukpal/job-distributor/internal/handler"
    "github.com/Golukpal/job-distributor/internal/repository"
    "github.com/Golukpal/job-distributor/internal/service"
)

func SetupRoutes(app *fiber.App, db *pgxpool.Pool) {
    healthHandler := handler.NewHealthHandler(db)

    jobRepo := repository.NewJobRepository(db)

    jobService := service.NewJobService(jobRepo)

    jobHandler := handler.NewJobHandler(jobService)

    app.Get("/health", healthHandler.Check)

    api := app.Group("/api/v1")

    api.Get("/health", healthHandler.Check)

    jobs := api.Group("/jobs")

    jobs.Post("/", jobHandler.CreateJob)
    jobs.Get("/:id", jobHandler.GetJob)
}