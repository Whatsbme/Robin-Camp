package models

import (
	"time"
)

// Movie 电影模型
type Movie struct {
	ID                        string      `json:"id" db:"id"`
	Title                     string      `json:"title" db:"title"`
	ReleaseDate               string      `json:"releaseDate" db:"release_date"`
	Genre                     string      `json:"genre" db:"genre"`
	Distributor               *string     `json:"distributor,omitempty" db:"distributor"`
	Budget                    *int64      `json:"budget,omitempty" db:"budget"`
	MPARating                 *string     `json:"mpaRating,omitempty" db:"mpa_rating"`
	BoxOffice                 *BoxOffice  `json:"boxOffice,omitempty" db:"-"`
	CreatedAt                 time.Time   `json:"-" db:"created_at"`
	UpdatedAt                 time.Time   `json:"-" db:"updated_at"`
}

// BoxOffice 票房信息
type BoxOffice struct {
	Revenue      Revenue `json:"revenue"`
	Currency     string  `json:"currency"`
	Source       string  `json:"source"`
	LastUpdated  string  `json:"lastUpdated"`
}

// Revenue 收入信息
type Revenue struct {
	Worldwide            int64 `json:"worldwide"`
	OpeningWeekendUSA    int64 `json:"openingWeekendUsa"`
}

// Rating 评分模型
type Rating struct {
	ID          string    `json:"id" db:"id"`
	MovieTitle  string    `json:"movieTitle" db:"movie_title"`
	RaterID     string    `json:"raterId" db:"rater_id"`
	Rating      float64   `json:"rating" db:"rating"`
	CreatedAt   time.Time `json:"-" db:"created_at"`
	UpdatedAt   time.Time `json:"-" db:"updated_at"`
}

// RatingAggregate 评分聚合
type RatingAggregate struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
}

// MoviePage 电影分页
type MoviePage struct {
	Items      []Movie `json:"items"`
	NextCursor *string `json:"nextCursor,omitempty"`
}

// MovieCreate 创建电影请求
type MovieCreate struct {
	Title       string  `json:"title" binding:"required,min=1"`
	Genre       string  `json:"genre" binding:"required"`
	ReleaseDate string  `json:"releaseDate" binding:"required"`
	Distributor *string `json:"distributor,omitempty"`
	Budget      *int64  `json:"budget,omitempty"`
	MPARating   *string `json:"mpaRating,omitempty"`
}

// RatingSubmit 提交评分请求
type RatingSubmit struct {
	Rating float64 `json:"rating" binding:"required,min=0.5,max=5.0"`
}

// RatingResult 评分结果
type RatingResult struct {
	MovieTitle string  `json:"movieTitle"`
	RaterID    string  `json:"raterId"`
	Rating     float64 `json:"rating"`
}

// Error 错误响应
type Error struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// BoxOfficeAPIResponse 票房API响应
type BoxOfficeAPIResponse struct {
	Title        string  `json:"title"`
	Distributor  string  `json:"distributor"`
	ReleaseDate  string  `json:"releaseDate"`
	Budget       int64   `json:"budget"`
	Revenue      Revenue `json:"revenue"`
	MPARating    string  `json:"mpaRating"`
}

