package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Golukpal/job-distributor/internal/model"
)

type JobRepository interface {
	CreateJob(
		ctx context.Context,
		job *model.Job,
	) (*model.Job, error)

	GetJobByID(
		ctx context.Context,
		id string,
	) (*model.Job, error)

	GetJobByIdempotencyKey(
		ctx context.Context,
		key string,
	) (*model.Job, error)
}

type JobService struct {
	Repo JobRepository
}

func NewJobService(repo JobRepository) *JobService {
	return &JobService{
		Repo: repo,
	}
}

type CreateJobInput struct {
	Type           string
	Payload        json.RawMessage
	MaxAttempts    int
	IdempotencyKey string
	ScheduledAt    *time.Time
}

func (s *JobService) CreateJob(
	ctx context.Context,
	input CreateJobInput,
) (*model.Job, error) {

	// Validate job type.
	if !isValidJobType(input.Type) {
		return nil, ErrInvalidJobType
	}

	// Validate payload.
	if !isValidPayload(input.Payload) {
		return nil, ErrInvalidPayload
	}

	// Set default retry attempts.
	if input.MaxAttempts == 0 {
		input.MaxAttempts = 3
	}

	if input.MaxAttempts < 1 || input.MaxAttempts > 10 {
		return nil, ErrInvalidAttempts
	}

	// Validate idempotency key.
	if len(input.IdempotencyKey) > 255 {
		return nil, ErrInvalidIdempotencyKey
	}

	// Set scheduled execution time.
	scheduledAt := time.Now().UTC()

	if input.ScheduledAt != nil {
		scheduledAt = input.ScheduledAt.UTC()

		if scheduledAt.After(time.Now().UTC().AddDate(1, 0, 0)) {
			return nil, ErrInvalidSchedule
		}
	}

	var idempotencyKey *string

	if input.IdempotencyKey != "" {
		idempotencyKey = &input.IdempotencyKey
	}

	job := &model.Job{
		Type:           input.Type,
		Payload:        input.Payload,
		Status:         model.JobPending,
		MaxAttempts:    input.MaxAttempts,
		ScheduledAt:    scheduledAt,
		IdempotencyKey: idempotencyKey,
	}

	return s.Repo.CreateJob(ctx, job)
}

func isValidJobType(jobType string) bool {
	if len(jobType) == 0 || len(jobType) > 100 {
		return false
	}

	for i, char := range jobType {
		if i == 0 {
			if char < 'a' || char > 'z' {
				return false
			}

			continue
		}

		valid := (char >= 'a' && char <= 'z') ||
			(char >= '0' && char <= '9') ||
			char == '_'

		if !valid {
			return false
		}
	}

	return true
}

func isValidPayload(payload json.RawMessage) bool {
    if len(payload) == 0 || len(payload) > 1024*1024 {
        return false
    }

    var data map[string]json.RawMessage

    if err := json.Unmarshal(payload, &data); err != nil {
        return false
    }

    return data != nil
}

func (s *JobService) GetJobByID(
    ctx context.Context,
    id string,
) (*model.Job, error) {

    job, err := s.Repo.GetJobByID(ctx, id)

    if err != nil {
        return nil, err
    }

    return job, nil
}
