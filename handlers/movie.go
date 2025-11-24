package handlers

import (
	"movie-rating-api/boxoffice"
	"movie-rating-api/database"
	"movie-rating-api/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateMovie 创建电影
func CreateMovie(c *gin.Context) {
	var req models.MovieCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error{
			Code:    "BAD_REQUEST",
			Message: "Invalid request body",
			Details: err.Error(),
		})
		return
	}

	movie, err := database.CreateMovie(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to create movie",
		})
		return
	}

	client := boxoffice.NewClient()
	boxOfficeData, err := client.GetBoxOffice(req.Title)
	
	if err == nil && boxOfficeData != nil {
		boxOffice := &models.BoxOffice{
			Revenue: models.Revenue{
				Worldwide:         boxOfficeData.Revenue.Worldwide,
				OpeningWeekendUSA: &boxOfficeData.Revenue.OpeningWeekendUSA,
			},
			Currency:    "USD",
			Source:      "BoxOfficeAPI",
			LastUpdated: time.Now().UTC().Format(time.RFC3339),
		}

		if movie.Distributor == nil && boxOfficeData.Distributor != "" {
			movie.Distributor = &boxOfficeData.Distributor
		}
		if movie.Budget == nil && boxOfficeData.Budget > 0 {
			movie.Budget = &boxOfficeData.Budget
		}
		if movie.MPARating == nil && boxOfficeData.MPARating != "" {
			movie.MPARating = &boxOfficeData.MPARating
		}

		movie.BoxOffice = boxOffice
		database.UpdateMovieBoxOffice(movie.Title, boxOffice)
	}

	location := "/movies/" + movie.Title
	c.Header("Location", location)
	c.JSON(http.StatusCreated, movie)
}

// ListMovies 列出电影
func ListMovies(c *gin.Context) {
	var q, genre, distributor, mpaRating *string
	var year, budget *int
	limit := 20 

	if val := c.Query("q"); val != "" {
		q = &val
	}
	if val := c.Query("genre"); val != "" {
		genre = &val
	}
	if val := c.Query("distributor"); val != "" {
		distributor = &val
	}
	if val := c.Query("mpaRating"); val != "" {
		mpaRating = &val
	}
	if val := c.Query("year"); val != "" {
		if y, err := strconv.Atoi(val); err == nil {
			year = &y
		}
	}
	if val := c.Query("budget"); val != "" {
		if b, err := strconv.Atoi(val); err == nil {
			budget = &b
		}
	}
	if val := c.Query("limit"); val != "" {
		if l, err := strconv.Atoi(val); err == nil && l > 0 {
			limit = l
		}
	}

	var cursor *string
	if val := c.Query("cursor"); val != "" {
		cursor = &val
	}

	page, err := database.ListMovies(q, genre, distributor, mpaRating, year, budget, limit, cursor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to list movies",
		})
		return
	}

	c.JSON(http.StatusOK, page)
}

// GetMovieByTitle 根据标题获取电影
func GetMovieByTitle(c *gin.Context) {
	title := c.Param("title")
	
	movie, err := database.GetMovieByTitle(title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to get movie",
		})
		return
	}

	if movie == nil {
		c.JSON(http.StatusNotFound, models.Error{
			Code:    "NOT_FOUND",
			Message: "Resource not found",
		})
		return
	}

	c.JSON(http.StatusOK, movie)
}
