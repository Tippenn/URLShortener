package handlers

import (
	"assignment/domains/url_shortener"
	"assignment/domains/url_shortener/models/dto"
	"assignment/domains/url_shortener/models/request"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type URLShortenerhttp struct {
	uc url_shortener.URLShortenerUseCase
}

func NewUserHttp(uc url_shortener.URLShortenerUseCase) *URLShortenerhttp {
	return &URLShortenerhttp{uc: uc}
}

func (handler *URLShortenerhttp) ShortenURL(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.ShortenRequest{}
	err := c.ShouldBindJSON(&requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := validator.New()
	err = validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	responses, err := handler.uc.ShortenURL(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"short_url":  responses.Short_url,
		"short_code": responses.Short_code,
	})
}

func (handler *URLShortenerhttp) SearchURL(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.SearchRequest{
		Short_code: c.Param("code"),
	}

	validate := validator.New()
	err := validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	meta := &dto.ClickMeta{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	}
	responses, err := handler.uc.SearchURL(ctx, requestBody, meta)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.Redirect(http.StatusFound, responses.Location)
}
