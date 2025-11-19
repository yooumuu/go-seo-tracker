package db

import (
	"time"

	"gorm.io/gorm"
)

type Check struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	URL          string    `json:"url"`
	Mode         string    `json:"mode"` // "single" or "site"
	Status       string    `json:"status"` // "pending", "processing", "completed", "failed"
	TotalPages   int       `json:"total_pages"`
	Processed    int       `json:"processed"`
	Duration     string    `json:"duration"`
	Pages        []Page    `gorm:"foreignKey:CheckID" json:"pages,omitempty"`
}

type Page struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	CheckID uint   `gorm:"index" json:"check_id"`
	URL     string `gorm:"index" json:"url"`
	Title   string `json:"title"`
	Status  int    `json:"status_code"`

	// SEO Metrics
	SEOMetric SEOMetric `gorm:"foreignKey:PageID" json:"seo"`

	// Links
	Links []Link `gorm:"foreignKey:PageID" json:"links"`

	// Analytics
	TrackingEvents []TrackingEvent `gorm:"foreignKey:PageID" json:"tracking_events"`
}

type SEOMetric struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	PageID uint `gorm:"uniqueIndex" json:"page_id"`

	TitleLength       int    `json:"title_length"`
	MetaDescription   string `json:"meta_description"`
	DescriptionLength int    `json:"description_length"`
	H1                string `json:"h1"`
	H1Count           int    `json:"h1_count"`
	Canonical         string `json:"canonical"`
}

type Link struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	PageID uint `gorm:"index" json:"page_id"`

	URL      string `json:"url"`
	Text     string `json:"text"`
	Type     string `json:"type"` // "internal", "external"
	StatusCode int    `json:"status_code"`
}

type TrackingEvent struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	PageID uint `gorm:"index" json:"page_id"`

	Type     string `json:"type"` // "mixpanel", "ga", "gtag"
	EventName string `json:"event_name"`
	Payload  string `json:"payload"` // JSON string of payload if available
}
