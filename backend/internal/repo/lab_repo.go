package repo

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"leetkob/internal/model"
)

// PublishTx defines the transactional database operations needed to publish a lab.
type PublishTx interface {
	GetLabForUpdate(ctx context.Context, labID int64) (*model.Lab, error)
	IsClassTA(ctx context.Context, classID, userID int64) (bool, error)
	CountPendingReviews(ctx context.Context, labID int64) (int64, error)
	UpdateLabPublished(ctx context.Context, labID, publishedBy int64, publishedAt time.Time) error
}

// LabRepository executes lab persistence operations.
type LabRepository interface {
	WithinPublishTx(ctx context.Context, fn func(tx PublishTx) error) error
}

// LabRepo is the GORM-backed LabRepository implementation.
type LabRepo struct {
	db *gorm.DB
}

// NewLabRepo constructs a new LabRepo.
func NewLabRepo(db *gorm.DB) *LabRepo {
	return &LabRepo{db: db}
}

// WithinPublishTx runs fn inside a single database transaction.
func (r *LabRepo) WithinPublishTx(ctx context.Context, fn func(tx PublishTx) error) error {
	if r.db == nil {
		return errors.New("database connection is nil")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&gormPublishTx{tx: tx})
	})
}

type gormPublishTx struct {
	tx *gorm.DB
}

func (t *gormPublishTx) GetLabForUpdate(ctx context.Context, labID int64) (*model.Lab, error) {
	var lab model.Lab
	err := t.tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", labID).
		First(&lab).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &lab, nil
}

func (t *gormPublishTx) IsClassTA(ctx context.Context, classID, userID int64) (bool, error) {
	var count int64
	err := t.tx.WithContext(ctx).
		Model(&model.ClassMember{}).
		Where("class_id = ? AND user_id = ? AND role = ?", classID, userID, "ta").
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (t *gormPublishTx) CountPendingReviews(ctx context.Context, labID int64) (int64, error) {
	var count int64
	err := t.tx.WithContext(ctx).
		Model(&model.ReviewItem{}).
		Where("lab_id = ? AND status = ?", labID, "pending").
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (t *gormPublishTx) UpdateLabPublished(ctx context.Context, labID, publishedBy int64, publishedAt time.Time) error {
	return t.tx.WithContext(ctx).
		Model(&model.Lab{}).
		Where("id = ?", labID).
		Updates(map[string]any{
			"published_at": publishedAt,
			"published_by": publishedBy,
		}).Error
}
