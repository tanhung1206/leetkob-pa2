package model

import "time"

type User struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	Email     string    `gorm:"column:email;uniqueIndex;not null;size:255"`
	Role      string    `gorm:"column:role;not null;size:32"` // admin | ta | student
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (User) TableName() string { return "users" }

type ClassMember struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ClassID   int64     `gorm:"column:class_id;not null;uniqueIndex:idx_class_user"`
	UserID    int64     `gorm:"column:user_id;not null;uniqueIndex:idx_class_user"`
	Role      string    `gorm:"column:role;not null;size:32"` // ta | student
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (ClassMember) TableName() string { return "class_members" }

type Lab struct {
	ID          int64      `gorm:"column:id;primaryKey;autoIncrement"`
	ClassID     int64      `gorm:"column:class_id;not null;index"`
	Title       string     `gorm:"column:title;not null;size:255"`
	DueAt       time.Time  `gorm:"column:due_at;not null"`
	PublishedAt *time.Time `gorm:"column:published_at"`
	PublishedBy *int64     `gorm:"column:published_by"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (Lab) TableName() string { return "labs" }

type ReviewItem struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	LabID     int64     `gorm:"column:lab_id;not null;index"`
	Status    string    `gorm:"column:status;not null;size:32"` // pending | reviewed
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (ReviewItem) TableName() string { return "review_items" }
