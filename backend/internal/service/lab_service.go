package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"leetkob/internal/auth"
	"leetkob/internal/repo"
)

var (
	ErrForbiddenRole = errors.New("forbidden role")
	ErrLabNotFound   = errors.New("lab not found")
	ErrInternal      = errors.New("internal error")
)

// LabNotClosedError indicates an attempt to publish a lab before its due_at deadline.
type LabNotClosedError struct {
	DueAt time.Time
}

func (e *LabNotClosedError) Error() string {
	return fmt.Sprintf("lab due date %s has not passed", e.DueAt.UTC().Format(time.RFC3339))
}

// ReviewsPendingError indicates that pending review queue items still exist for the lab.
type ReviewsPendingError struct {
	PendingCount int
}

func (e *ReviewsPendingError) Error() string {
	return fmt.Sprintf("%d review queue items are still pending", e.PendingCount)
}

// PublishResult holds the outcome of publishing a lab.
type PublishResult struct {
	LabID       int64
	Status      string
	PublishedAt time.Time
	PublishedBy int64
	Replayed    bool
}

// LabService implements business rules for lab endpoints.
type LabService struct {
	repo  repo.LabRepository
	nowFn func() time.Time
}

// NewLabService creates a new LabService.
func NewLabService(labRepo repo.LabRepository, nowFn func() time.Time) *LabService {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &LabService{
		repo:  labRepo,
		nowFn: nowFn,
	}
}

// PublishLab transitions a lab to published or replays an existing publication idempotently.
func (s *LabService) PublishLab(ctx context.Context, caller auth.Claims, labID int64) (*PublishResult, error) {
	if caller.Role != "ta" {
		return nil, ErrForbiddenRole
	}

	var result *PublishResult
	err := s.repo.WithinPublishTx(ctx, func(tx repo.PublishTx) error {
		lab, err := tx.GetLabForUpdate(ctx, labID)
		if err != nil {
			return err
		}
		if lab == nil {
			return ErrLabNotFound
		}

		isTA, err := tx.IsClassTA(ctx, lab.ClassID, caller.UserID)
		if err != nil {
			return err
		}
		if !isTA {
			return ErrLabNotFound
		}

		if lab.PublishedAt != nil {
			var publishedBy int64
			if lab.PublishedBy != nil {
				publishedBy = *lab.PublishedBy
			}
			result = &PublishResult{
				LabID:       lab.ID,
				Status:      "published",
				PublishedAt: lab.PublishedAt.UTC(),
				PublishedBy: publishedBy,
				Replayed:    true,
			}
			return nil
		}

		now := s.nowFn().UTC().Truncate(time.Microsecond)
		dueAt := lab.DueAt.UTC()
		if now.Before(dueAt) {
			return &LabNotClosedError{DueAt: dueAt}
		}

		pendingCount, err := tx.CountPendingReviews(ctx, lab.ID)
		if err != nil {
			return err
		}
		if pendingCount > 0 {
			return &ReviewsPendingError{PendingCount: int(pendingCount)}
		}

		if err := tx.UpdateLabPublished(ctx, lab.ID, caller.UserID, now); err != nil {
			return err
		}

		result = &PublishResult{
			LabID:       lab.ID,
			Status:      "published",
			PublishedAt: now,
			PublishedBy: caller.UserID,
			Replayed:    false,
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrLabNotFound) {
			return nil, ErrLabNotFound
		}
		var notClosedErr *LabNotClosedError
		if errors.As(err, &notClosedErr) {
			return nil, notClosedErr
		}
		var pendingErr *ReviewsPendingError
		if errors.As(err, &pendingErr) {
			return nil, pendingErr
		}
		return nil, ErrInternal
	}

	return result, nil
}
