package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"movie-rating-api/internal/models"
	"movie-rating-api/internal/services"
)

type MovieHandler struct {
	movieService *services.MovieService
}

func NewMovieHandler(movieService *services.MovieService) *MovieHandler {
	return &MovieHandler{
		movieService: movieService,
	}
}

func (h *MovieHandler) CreateMovie(c *gin.Context) {
	var movieCreate models.MovieCreate
	if err := c.ShouldBindJSON(&movieCreate); err != nil {
		c.JSON(http.StatusBadRequest, models.Error{
			Code:    "BAD_REQUEST",
			Message: "Invalid request body",
			Details: err.Error(),
		})
		return
	}

	movie, err := h.movieService.CreateMovie(&movieCreate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to create movie",
			Details: err.Error(),
		})
		return
	}

	// 设置Location头
	c.Header("Location", "/movies/"+movie.ID)

	c.JSON(http.StatusCreated, movie)
}

func (h *MovieHandler) ListMovies(c *gin.Context) {
	// 获取查询参数
	params := make(map[string]string)
	
	if q := c.Query("q"); q != "" {
		params["q"] = q
	}
	if year := c.Query("year"); year != "" {
		params["year"] = year
	}
	if genre := c.Query("genre"); genre != "" {
		params["genre"] = genre
	}
	if distributor := c.Query("distributor"); distributor != "" {
		params["distributor"] = distributor
	}
	if budget := c.Query("budget"); budget != "" {
		params["budget"] = budget
	}
	if mpaRating := c.Query("mpaRating"); mpaRating != "" {
		params["mpaRating"] = mpaRating
	}
	if limit := c.Query("limit"); limit != "" {
		params["limit"] = limit
	}
	if cursor := c.Query("cursor"); cursor != "" {
		params["cursor"] = cursor
	}

	moviePage, err := h.movieService.ListMovies(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to list movies",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, moviePage)
}

