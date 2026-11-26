package usecase

import (
	"assignment/domains/url_shortener"
	"assignment/domains/url_shortener/models/dto"
	"assignment/domains/url_shortener/models/request"
	"assignment/domains/url_shortener/models/response"
	"context"
	"math/rand/v2"

	"github.com/google/uuid"
)

type urlShortenerUsecase struct {
	repository url_shortener.URLShortenerRepository
	baseURL    string
}

func NewURLShortenerUseCase(repo url_shortener.URLShortenerRepository, baseURL string) url_shortener.URLShortenerUseCase {
	return urlShortenerUsecase{repository: repo,
		baseURL: baseURL}
}

// SearchURL implements [url_shortener.URLShortenerUseCase].
func (u urlShortenerUsecase) SearchURL(ctx context.Context, requests *request.SearchRequest, clickMeta *dto.ClickMeta) (*response.SearchResponse, error) {
	urlmap, err := u.repository.FindURLbyCode(requests.Short_code)
	if err != nil {
		return nil, err
	}
	//track stats for URL_clicks
	u.repository.CreateURLClick(ctx,
		uuid.New().String(),
		urlmap.ID,
		clickMeta.IPAddress,
		clickMeta.UserAgent,
	)

	//return the url
	return &response.SearchResponse{
		Location: urlmap.Long_url,
	}, err
}

// ShortenURL implements [url_shortener.URLShortenerUseCase].
func (u urlShortenerUsecase) ShortenURL(ctx context.Context, requests *request.ShortenRequest) (*response.ShortenResponse, error) {
	//Check if already existed

	urlmap, err := u.repository.CheckForSameURL(requests.Long_url)
	if err != nil {
		return nil, err
	}
	//if already exist, then return existed url
	if urlmap != nil {

		return &response.ShortenResponse{
			Short_url:  u.baseURL + "/" + urlmap.Short_code,
			Short_code: urlmap.Short_code,
		}, err
		//if not, then create new one
	} else {
		generatedCode := generateCode(u, 8)
		for {
			exists, err := u.repository.CheckForDuplicateShortCode(generatedCode)
			if err != nil {
				return nil, err // a real DB problem, stop here
			}
			if !exists {
				break
			}
			generatedCode = generateCode(u, 8)
		}
		urlmap, err = u.repository.CreateURLMapping(
			ctx,
			uuid.New().String(),
			generatedCode,
			requests.Long_url,
		)
		return &response.ShortenResponse{
			Short_url:  u.baseURL + "/" + urlmap.Short_code,
			Short_code: urlmap.Short_code,
		}, err
	}
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode(u urlShortenerUsecase, length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.IntN(len(charset))]
	}

	u.repository.CheckForDuplicateShortCode(string(b))
	return string(b)
}
