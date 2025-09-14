package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type Classification struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	ImageURL        string    `json:"image_url"`
	Classifications JSONB     `json:"classifications" gorm:"type:jsonb"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// JSONB type custom
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	return json.Unmarshal(value.([]byte), j)
}
