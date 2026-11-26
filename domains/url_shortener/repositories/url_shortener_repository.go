package repositories

import (
	"assignment/domains/url_shortener"
	"assignment/domains/url_shortener/entities"
	"assignment/infrastructure"
	"context"
	"time"
)

type DatabaseURLShortenerRepository struct {
	Database infrastructure.Database
}

func NewDatabaseUserRepository(storage infrastructure.Database) url_shortener.URLShortenerRepository {
	return DatabaseURLShortenerRepository{
		Database: storage,
	}
}

// CreateURLClick implements [url_shortener.URLShortenerRepository].
func (d DatabaseURLShortenerRepository) CreateURLClick(ctx context.Context, clickId string, mappingId string, ip_address string, user_agent string) (*entities.URL_click, error) {
	created := time.Now()
	mapping := &entities.URL_click{
		ID:         clickId,
		Mapping_id: mappingId,
		Ip_address: ip_address,
		User_agent: user_agent,
		CreatedAt:  &created,
	}

	result := d.Database.GetInstance().Create(mapping)
	if result.Error != nil {
		return nil, result.Error
	}

	return mapping, nil
}

// CheckForDuplicateShortCode implements [url_shortener.URLShortenerRepository].
func (d DatabaseURLShortenerRepository) CheckForDuplicateShortCode(shortCode string) (bool, error) {
	var count int64
	err := d.Database.GetInstance().
		Model(&entities.URL_mapping{}).
		Where("short_code = ?", shortCode).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateURLMapping implements [url_shortener.URLShortenerRepository].
func (d DatabaseURLShortenerRepository) CreateURLMapping(ctx context.Context, userId string, short_code string, long_url string) (*entities.URL_mapping, error) {
	expiry := time.Now().Add(1 * time.Hour)
	mapping := &entities.URL_mapping{
		ID:         userId,
		Short_code: short_code,
		Long_url:   long_url,
		CreatedAt:  time.Now(),
		ExpiresAt:  &expiry,
	}

	result := d.Database.GetInstance().Create(mapping)
	if result.Error != nil {
		return nil, result.Error
	}

	return mapping, nil
}

// FindURLbyCode implements [url_shortener.URLShortenerRepository].
func (d DatabaseURLShortenerRepository) FindURLbyCode(code string) (*entities.URL_mapping, error) {
	var mapping *entities.URL_mapping
	result := d.Database.GetInstance().
		Where("short_code = ?", code).
		Limit(1).
		Find(&mapping)

	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return mapping, nil
}

// CheckForSameURL implements [url_shortener.URLShortenerRepository].
func (d DatabaseURLShortenerRepository) CheckForSameURL(long_url string) (*entities.URL_mapping, error) {
	var mapping *entities.URL_mapping
	result := d.Database.GetInstance().
		Where("long_url = ? AND (expires_at IS NULL OR expires_at > ?)", long_url, time.Now()).
		Order("created_at DESC").
		Limit(1).
		Find(&mapping)

	if result.Error != nil {
		return nil, result.Error // a real DB error
	}
	if result.RowsAffected == 0 {
		return nil, nil // not found, which is fine
	}

	return mapping, nil
}
