package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"movie-rating-api/internal/models"
	"movie-rating-api/internal/services"
)

type RatingHandler struct {
	ratingService *services.RatingService
}

func NewRatingHandler(ratingService *services.RatingService) *RatingHandler {
	return &RatingHandler{
		ratingService: ratingService,
	}
}

func (h *RatingHandler) SubmitRating(c *gin.Context) {
	title := c.Param("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, models.Error{
			Code:    "BAD_REQUEST",
			Message: "Movie title is required",
		})
		return
	}

	// 获取rater_id从中间件
	raterID, exists := c.Get("rater_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.Error{
			Code:    "UNAUTHORIZED",
			Message: "Missing or invalid authentication information",
		})
		return
	}

	var ratingSubmit models.RatingSubmit
	if err := c.ShouldBindJSON(&ratingSubmit); err != nil {
		c.JSON(http.StatusBadRequest, models.Error{
			Code:    "BAD_REQUEST",
			Message: "Invalid request body",
			Details: err.Error(),
		})
		return
	}

	// 验证评分值
	if ratingSubmit.Rating < 0.5 || ratingSubmit.Rating > 5.0 {
		c.JSON(http.StatusUnprocessableEntity, models.Error{
			Code:    "INVALID_RATING",
			Message: "Rating must be between 0.5 and 5.0",
		})
		return
	}

	// 检查评分步长（必须是0.5的倍数）
	if (ratingSubmit.Rating*2) != float64(int(ratingSubmit.Rating*2)) {
		c.JSON(http.StatusUnprocessableEntity, models.Error{
			Code:    "INVALID_RATING_STEP",
			Message: "Rating must be in steps of 0.5",
		})
		return
	}

	result, err := h.ratingService.SubmitRating(title, raterID.(string), ratingSubmit.Rating)
	if err != nil {
		if err.Error() == "movie not found" {
			c.JSON(http.StatusNotFound, models.Error{
				Code:    "NOT_FOUND",
				Message: "Resource not found",
			})
			return
		}
		if err.Error() == "invalid rating value" {
			c.JSON(http.StatusUnprocessableEntity, models.Error{
				Code:    "INVALID_RATING",
				Message: "Invalid rating value",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to submit rating",
			Details: err.Error(),
		})
		return
	}

	// 检查是否是更新操作（通过查询现有评分）
	// 简化处理：总是返回200，因为使用了UPSERT
	c.JSON(http.StatusOK, result)
}

func (h *RatingHandler) GetRatingAggregate(c *gin.Context) {
	title := c.Param("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, models.Error{
			Code:    "BAD_REQUEST",
			Message: "Movie title is required",
		})
		return
	}

	aggregate, err := h.ratingService.GetRatingAggregate(title)
	if err != nil {
		if err.Error() == "movie not found" {
			c.JSON(http.StatusNotFound, models.Error{
				Code:    "NOT_FOUND",
				Message: "Resource not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to get rating aggregate",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, aggregate)
}

