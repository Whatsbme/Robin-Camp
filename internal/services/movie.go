package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"movie-rating-api/internal/models"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type MovieService struct {
	db              *sql.DB
	boxOfficeService *BoxOfficeService
}

func NewMovieService(db *sql.DB, boxOfficeService *BoxOfficeService) *MovieService {
	return &MovieService{
		db:              db,
		boxOfficeService: boxOfficeService,
	}
}

func (s *MovieService) CreateMovie(movieCreate *models.MovieCreate) (*models.Movie, error) {
	// 生成电影ID
	movieID := "m_" + uuid.New().String()[:8]

	// 开始事务
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// 插入电影记录
	query := `
		INSERT INTO movies (id, title, release_date, genre, distributor, budget, mpa_rating)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	
	_, err = tx.Exec(query, movieID, movieCreate.Title, movieCreate.ReleaseDate, 
		movieCreate.Genre, movieCreate.Distributor, movieCreate.Budget, movieCreate.MPARating)
	if err != nil {
		return nil, fmt.Errorf("failed to insert movie: %w", err)
	}

	// 尝试获取票房数据
	boxOfficeData, err := s.boxOfficeService.GetBoxOfficeData(movieCreate.Title)
	var boxOffice *models.BoxOffice
	
	if err == nil && boxOfficeData != nil {
		// 更新票房信息到数据库
		updateQuery := `
			UPDATE movies 
			SET box_office_revenue_worldwide = $1,
				box_office_revenue_opening_weekend_usa = $2,
				box_office_currency = $3,
				box_office_source = $4,
				box_office_last_updated = $5
			WHERE id = 6
		`
		
		_, err = tx.Exec(updateQuery, 
			boxOfficeData.Revenue.Worldwide,
			boxOfficeData.Revenue.OpeningWeekendUSA,
			"USD", // 默认货币
			"BoxOfficeAPI",
			time.Now().UTC(),
			movieID)
		
		if err == nil {
			// 创建BoxOffice对象
			boxOffice = &models.BoxOffice{
				Revenue: models.Revenue{
					Worldwide:         boxOfficeData.Revenue.Worldwide,
					OpeningWeekendUSA: boxOfficeData.Revenue.OpeningWeekendUSA,
				},
				Currency:    "USD",
				Source:      "BoxOfficeAPI",
				LastUpdated: time.Now().UTC().Format(time.RFC3339),
			}
		}
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// 构建返回的电影对象
	movie := &models.Movie{
		ID:          movieID,
		Title:       movieCreate.Title,
		ReleaseDate: movieCreate.ReleaseDate,
		Genre:       movieCreate.Genre,
		Distributor: movieCreate.Distributor,
		Budget:      movieCreate.Budget,
		MPARating:   movieCreate.MPARating,
		BoxOffice:   boxOffice,
	}

	return movie, nil
}

func (s *MovieService) ListMovies(params map[string]string) (*models.MoviePage, error) {
	// 构建查询条件
	whereClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	// 关键词搜索
	if q, exists := params["q"]; exists && q != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("title ILIKE $%d", argIndex))
		args = append(args, "%"+q+"%")
		argIndex++
	}

	// 年份过滤
	if year, exists := params["year"]; exists && year != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("EXTRACT(YEAR FROM release_date) = $%d", argIndex))
		args = append(args, year)
		argIndex++
	}

	// 类型过滤
	if genre, exists := params["genre"]; exists && genre != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("LOWER(genre) = LOWER($%d)", argIndex))
		args = append(args, genre)
		argIndex++
	}

	// 发行商过滤
	if distributor, exists := params["distributor"]; exists && distributor != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("LOWER(distributor) = LOWER($%d)", argIndex))
		args = append(args, distributor)
		argIndex++
	}

	// 预算过滤
	if budget, exists := params["budget"]; exists && budget != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("budget <= $%d", argIndex))
		args = append(args, budget)
		argIndex++
	}

	// MPA评级过滤
	if mpaRating, exists := params["mpaRating"]; exists && mpaRating != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("mpa_rating = $%d", argIndex))
		args = append(args, mpaRating)
		argIndex++
	}

	// 分页参数
	limit := 20
	if limitStr, exists := params["limit"]; exists && limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// 构建WHERE子句
	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// 处理游标分页
	offset := 0
	if cursor, exists := params["cursor"]; exists && cursor != "" {
		// 解码游标
		if decoded, err := url.QueryUnescape(cursor); err == nil {
			if o, err := strconv.Atoi(decoded); err == nil {
				offset = o
			}
		}
	}

	// 查询电影
	query := fmt.Sprintf(`
		SELECT id, title, release_date, genre, distributor, budget, mpa_rating,
			   box_office_revenue_worldwide, box_office_revenue_opening_weekend_usa,
			   box_office_currency, box_office_source, box_office_last_updated
		FROM movies
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query movies: %w", err)
	}
	defer rows.Close()

	var movies []models.Movie
	for rows.Next() {
		var movie models.Movie
		var boxOfficeRevenueWorldwide, boxOfficeRevenueOpeningWeekendUSA sql.NullInt64
		var boxOfficeCurrency, boxOfficeSource, boxOfficeLastUpdated sql.NullString

		err := rows.Scan(
			&movie.ID, &movie.Title, &movie.ReleaseDate, &movie.Genre,
			&movie.Distributor, &movie.Budget, &movie.MPARating,
			&boxOfficeRevenueWorldwide, &boxOfficeRevenueOpeningWeekendUSA,
			&boxOfficeCurrency, &boxOfficeSource, &boxOfficeLastUpdated,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan movie: %w", err)
		}

		// 构建BoxOffice对象
		if boxOfficeRevenueWorldwide.Valid {
			movie.BoxOffice = &models.BoxOffice{
				Revenue: models.Revenue{
					Worldwide:         boxOfficeRevenueWorldwide.Int64,
					OpeningWeekendUSA: boxOfficeRevenueOpeningWeekendUSA.Int64,
				},
				Currency:    boxOfficeCurrency.String,
				Source:      boxOfficeSource.String,
				LastUpdated: boxOfficeLastUpdated.String,
			}
		}

		movies = append(movies, movie)
	}

	// 检查是否有更多数据
	hasMore := len(movies) == limit
	var nextCursor *string
	if hasMore {
		nextCursorStr := url.QueryEscape(strconv.Itoa(offset + limit))
		nextCursor = &nextCursorStr
	}

	return &models.MoviePage{
		Items:      movies,
		NextCursor: nextCursor,
	}, nil
}

func (s *MovieService) GetMovieByTitle(title string) (*models.Movie, error) {
	query := `
		SELECT id, title, release_date, genre, distributor, budget, mpa_rating,
			   box_office_revenue_worldwide, box_office_revenue_opening_weekend_usa,
			   box_office_currency, box_office_source, box_office_last_updated
		FROM movies
		WHERE title = $1
	`

	var movie models.Movie
	var boxOfficeRevenueWorldwide, boxOfficeRevenueOpeningWeekendUSA sql.NullInt64
	var boxOfficeCurrency, boxOfficeSource, boxOfficeLastUpdated sql.NullString

	err := s.db.QueryRow(query, title).Scan(
		&movie.ID, &movie.Title, &movie.ReleaseDate, &movie.Genre,
		&movie.Distributor, &movie.Budget, &movie.MPARating,
		&boxOfficeRevenueWorldwide, &boxOfficeRevenueOpeningWeekendUSA,
		&boxOfficeCurrency, &boxOfficeSource, &boxOfficeLastUpdated,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("movie not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query movie: %w", err)
	}

	// 构建BoxOffice对象
	if boxOfficeRevenueWorldwide.Valid {
		movie.BoxOffice = &models.BoxOffice{
			Revenue: models.Revenue{
				Worldwide:         boxOfficeRevenueWorldwide.Int64,
				OpeningWeekendUSA: boxOfficeRevenueOpeningWeekendUSA.Int64,
			},
			Currency:    boxOfficeCurrency.String,
			Source:      boxOfficeSource.String,
			LastUpdated: boxOfficeLastUpdated.String,
		}
	}

	return &movie, nil
}

