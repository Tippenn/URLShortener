package entities

import "time"

type URL_click struct {
	ID         string `gorm:"primaryKey"`
	Mapping_id string `gorm:"not null;index"`
	Ip_address string
	User_agent string
	CreatedAt  *time.Time
}
