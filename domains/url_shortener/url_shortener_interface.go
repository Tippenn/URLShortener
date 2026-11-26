package url_shortener

import (
	"assignment/domains/url_shortener/entities"
	"assignment/domains/url_shortener/models/dto"
	"assignment/domains/url_shortener/models/request"
	"assignment/domains/url_shortener/models/response"
	"context"
)

type URLShortenerUseCase interface {
	ShortenURL(ctx context.Context, requests *request.ShortenRequest) (*response.ShortenResponse, error)
	SearchURL(ctx context.Context, requests *request.SearchRequest, clickMeta *dto.ClickMeta) (*response.SearchResponse, error)
}

type URLShortenerRepository interface {
	FindURLbyCode(code string) (*entities.URL_mapping, error)
	CreateURLMapping(ctx context.Context, userId string, short_code string, long_url string) (*entities.URL_mapping, error)
	CreateURLClick(ctx context.Context, clickId string, mappingId string, ip_address string, user_agent string) (*entities.URL_click, error)
	CheckForDuplicateShortCode(short_code string) (bool, error)
	CheckForSameURL(long_url string) (*entities.URL_mapping, error)
}
