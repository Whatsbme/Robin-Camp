 # 电影评分API

 **一个基于Go语言开发的电影评分API服务，支持电影管理、评分系统、票房数据集成等功能。**

 ## 项目概述

 本项目实现了一个完整的电影评分系统，包括以下核心功能： 
 * 电影信息的CRUD操作
 * 用户评分系统
 * 票房数据自动集成
 * 电影搜索和分页
 * 认证和权限控制SQL
 * 健康检查端点
  

 ## 技术栈

  ### 数据库选型  

   #### PostgreSQL 15

 理由：
 - **数据一致性要求高** : 电影评分系统对数据一致性高，PostgreSQL的特性符合；
 - **支持复杂查询** : 该系统支持多条件搜索、聚合查询等复杂操作，PostgreSQL表现优秀；
 - **支持JSON** : PostgreSQL对JSON类型的原生支持有相当价值；
 - **成熟稳定** : 得到生产与市场的长期认可，问题容易解决。

  ### 数据库设计

   #### 电影表

   CREATE TABLE IF NOT EXISTS movies (
    id VARCHAR(50) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    release_date DATE NOT NULL,
    genre VARCHAR(100) NOT NULL,
    distributor VARCHAR(255),
    budget BIGINT,
    mpa_rating VARCHAR(10),
    box_office_revenue_worldwide BIGINT,
    box_office_revenue_opening_weekend_usa BIGINT,
    box_office_currency VARCHAR(10),
    box_office_source VARCHAR(100),
    box_office_last_updated TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
   );

   #### 评分表
   CREATE TABLE IF NOT EXISTS ratings (
    id VARCHAR(50) PRIMARY KEY,
    movie_title VARCHAR(255) NOT NULL,
    rater_id VARCHAR(100) NOT NULL,
    rating DECIMAL(2,1) NOT NULL CHECK (rating >= 0.5 AND rating <= 5.0 AND (rating * 2)::INTEGER = (rating * 2)),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_movie_rater UNIQUE (movie_title, rater_id),
    FOREIGN KEY (movie_title) REFERENCES movies(title) ON DELETE CASCADE
   );

 ### 后端服务选型

  #### GO

  #### Gin
  >Gin框架轻量高效，中间件丰富，适合RESTful API

 ### 后端服务设计

  #### **HTTP Layer** : 
  > Gin Router、 Middleware、 CORS

  ##### 技术栈： Gin Web Framework
   // API路由组
	 api := router.Group("/")
	{
		// 电影相关路由
		 movies := api.Group("/movies")
		 {
        movies.GET("", movieHandler.ListMovies)
        movies.POST("", middleware.RequireAuth(cfg.AuthToken), movieHandler.CreateMovie)
        movies.GET("/:title/rating", ratingHandler.GetRatingAggregate)
        movies.POST("/:title/ratings", middleware.RequireRaterID(), ratingHandler.SubmitRating)
		 }
  }

  ##### 中间件

  * gin.Logger() : 请求日志记录
  * gin.Recovery() : 异常恢复
  * RequireAuth() : Bearer Token 认证
  * RequireRaterID() : 头部认证
  

  

  #### **Handler Layer** :  
  > MovieHandler、 RatingHandler、 HealthCheck

    type MovieHandler struct {
      movieService *services.MovieService  // 依赖注入
  }

  func (h *MovieHandler) CreateMovie(c *gin.Context) {
      // 1. 参数绑定和验证
      var movieCreate models.MovieCreate
      if err := c.ShouldBindJSON(&movieCreate); err != nil {
          // 错误处理
      }
      
      // 2. 调用业务逻辑
      movie, err := h.movieService.CreateMovie(&movieCreate)
      
      // 3. 响应格式化
      c.JSON(http.StatusCreated, movie)
  }
  #### **Service Layer** : 
  > MovieService、 RatingService、 BoxofficeSvc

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

  func (s *MovieService) CreateMovie(movieCreate *models.MovieCreate) ( *models.Movie, error) {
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

  #### **Database Layer** : 
  > PostgreSQL、 External API、 Config

   ##### 数据库层
    type Database struct {
      *sql.DB
    }
    func Init(databaseURL string) (*sql.DB, error) {
      db, err := sql.Open("postgres", databaseURL)
      if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
      }

      // 测试连接
      if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
      }
    }

   ##### 外部服务集成

    type BoxOfficeService struct {
      baseURL string
      apiKey  string
      client  *http.Client  // HTTP客户端
    }
  


 ## 优化思考

  在实现过程中，我发现这种分层架构确实带来了很多好处，但也有些需要注意的地方：
  * **避免过度分层** ：有时候简单的CRUD操作不需要经过所有层
  * **错误处理一致性** ：需要确保每层的错误处理方式一致
  * **性能考虑** ：层间调用会有一定的性能开销，需要权衡
  这种架构模式在这样的项目中，既保证了代码的可维护性，又不会引入过多的复杂性。




 ## 项目总结
 本次项目是一个功能完整、架构清晰的后端服务。它不仅在技术上实现了所有需求功能，更重要的是在代码质量、可维护性和扩展性方面都达到了较高标准。


