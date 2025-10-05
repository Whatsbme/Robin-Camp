package services

import (
	"database/sql"
	"fmt"
	"movie-rating-api/internal/models"
	"strconv"

	"github.com/google/uuid"
)

type RatingService struct {
	db *sql.DB
}

func NewRatingService(db *sql.DB) *RatingService {
	return &RatingService{
		db: db,
	}
}

func (s *RatingService) SubmitRating(movieTitle, raterID string, rating float64) (*models.RatingResult, error) {
	// 验证评分值是否有效（0.5到5.0，步长0.5）
	if rating < 0.5 || rating > 5.0 || (rating*2) != float64(int(rating*2)) {
		return nil, fmt.Errorf("invalid rating value")
	}

	// 检查电影是否存在
	var movieExists bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM movies WHERE title = $1)", movieTitle).Scan(&movieExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check movie existence: %w", err)
	}
	if !movieExists {
		return nil, fmt.Errorf("movie not found")
	}

	// 使用PostgreSQL的UPSERT功能 (ON CONFLICT)
	ratingID := "r_" + uuid.New().String()[:8]
	
	query := `
		INSERT INTO ratings (id, movie_title, rater_id, rating)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (movie_title, rater_id) 
		DO UPDATE SET 
			rating = EXCLUDED.rating,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`
	
	err = s.db.QueryRow(query, ratingID, movieTitle, raterID, rating).Scan(&ratingID)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert rating: %w", err)
	}

	return &models.RatingResult{
		MovieTitle: movieTitle,
		RaterID:    raterID,
		Rating:     rating,
	}, nil
}

func (s *RatingService) GetRatingAggregate(movieTitle string) (*models.RatingAggregate, error) {
	// 检查电影是否存在
	var movieExists bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM movies WHERE title = $1)", movieTitle).Scan(&movieExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check movie existence: %w", err)
	}
	if !movieExists {
		return nil, fmt.Errorf("movie not found")
	}

	// 查询评分聚合
	query := `
		SELECT 
			ROUND(AVG(rating), 1) as average,
			COUNT(*) as count
		FROM ratings 
		WHERE movie_title = $1
	`

	var average sql.NullFloat64
	var count int

	err = s.db.QueryRow(query, movieTitle).Scan(&average, &count)
	if err != nil {
		return nil, fmt.Errorf("failed to query rating aggregate: %w", err)
	}

	// 如果没有评分，返回0
	if !average.Valid {
		return &models.RatingAggregate{
			Average: 0.0,
			Count:   0,
		}, nil
	}

	// 确保平均值保留1位小数
	avgStr := fmt.Sprintf("%.1f", average.Float64)
	avg, _ := strconv.ParseFloat(avgStr, 64)

	return &models.RatingAggregate{
		Average: avg,
		Count:   count,
	}, nil
}

