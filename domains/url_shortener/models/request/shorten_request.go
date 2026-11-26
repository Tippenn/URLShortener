package request

type ShortenRequest struct {
	Long_url string `json:"long_url" validate:"required"`
}
