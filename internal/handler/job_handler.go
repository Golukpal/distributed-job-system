package handler

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Golukpal/job-distributor/internal/repository"
	"github.com/Golukpal/job-distributor/internal/service"
)

type JobHandler struct {
	JobService *service.JobService
}

func NewJobHandler(jobService *service.JobService) *JobHandler {
	return &JobHandler{
		JobService: jobService,
	}
}

type CreateJobRequest struct {
    Type        string          `json:"type"`
    Payload     json.RawMessage `json:"payload"`
    MaxAttempts int             `json:"max_attempts"`
    ScheduledAt *time.Time      `json:"scheduled_at"`
}

func (h *JobHandler) CreateJob(c *fiber.Ctx) error {
    var req CreateJobRequest

    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "invalid request body",
        })
    }

    idempotencyKey := strings.TrimSpace(
        c.Get("Idempotency-Key"),
    )

    ctx, cancel := context.WithTimeout(
        c.Context(),
        5*time.Second,
    )
    defer cancel()

    job, err := h.JobService.CreateJob(
        ctx,
        service.CreateJobInput{
            Type:            strings.TrimSpace(req.Type),
            Payload:         req.Payload,
            MaxAttempts:     req.MaxAttempts,
            IdempotencyKey: idempotencyKey,
            ScheduledAt:     req.ScheduledAt,
        },
    )

    if err != nil {
        switch {
        case errors.Is(err, service.ErrInvalidJobType):
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "invalid job type",
            })

        case errors.Is(err, service.ErrInvalidPayload):
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "invalid job payload",
            })

        case errors.Is(err, service.ErrInvalidAttempts):
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "max_attempts must be between 1 and 10",
            })

        case errors.Is(err, service.ErrInvalidSchedule):
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "scheduled time cannot be more than one year in the future",
            })

        case errors.Is(err, service.ErrInvalidIdempotencyKey):
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "invalid idempotency key",
            })

        default:
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "error": "failed to create job",
            })
        }
    }

    return c.Status(fiber.StatusCreated).JSON(job)
}

func (h *JobHandler) GetJob(c *fiber.Ctx) error {
    id := strings.TrimSpace(c.Params("id"))

    if id == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "job ID is required",
        })
    }

    ctx, cancel := context.WithTimeout(
        c.Context(),
        5*time.Second,
    )
    defer cancel()

    job, err := h.JobService.GetJobByID(ctx, id)

    if errors.Is(err, repository.ErrJobNotFound) {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "job not found",
        })
    }

    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "failed to retrieve job",
        })
    }

    return c.Status(fiber.StatusOK).JSON(job)
}

func timeBoundContext(c *fiber.Ctx) (context.Context, context.CancelFunc) {
	return context.WithTimeout(
		c.Context(),
		5*time.Second,
	)
}
