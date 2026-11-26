package request

type SearchRequest struct {
	Short_code string `json:"short_code" validate:"required"`
}
