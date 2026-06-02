package post

import (
	"time"

	"go-crud-app/internal/modules/user"
	"gorm.io/gorm"
)

type Post struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`
	User        user.User      `gorm:"foreignKey:UserID" json:"user"`
	Title       string         `gorm:"size:150;not null" json:"title"`
	Slug        string         `gorm:"size:180;uniqueIndex;not null" json:"slug"`
	Content     string         `gorm:"type:text;not null" json:"content"`
	ImagePath   string         `gorm:"size:255" json:"-"`
	ImageURL    string         `gorm:"size:255" json:"image_url"`
	Status      string         `gorm:"size:30;default:draft" json:"status"`
	PublishedAt *time.Time     `json:"published_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
