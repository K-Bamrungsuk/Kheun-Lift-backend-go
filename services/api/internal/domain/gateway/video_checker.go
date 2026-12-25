package gateway

import (
	"context"

	"kheun-Lift-backend-go/services/api/internal/domain/entity"
)

type VideoChecker interface {
	// Check fails with *errs.VideoCheckError.
	Check(ctx context.Context, job entity.LiftVideoCheckJob) (entity.VideoCheckResult, error)
}
