package entities

import "time"

type URL_mapping struct {
	ID         string `gorm:"primaryKey"`
	Short_code string `gorm:"size:10;uniqueIndex;not null"`
	Long_url   string `gorm:"not null"`
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	Click      []URL_click `gorm:"foreignKey:MappingID"`
}
