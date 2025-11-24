package handlers

import (
	"movie-rating-api/database"
	"movie-rating-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SubmitRating 提交评分
func SubmitRating(c *gin.Context) {
	title := c.Param("title")
	raterID, exists := c.Get("raterId")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.Error{
			Code:    "UNAUTHORIZED",
			Message: "Missing or invalid authentication information",
		})
		return
	}

	var req models.RatingSubmit
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error{
			Code:    "BAD_REQUEST",
			Message: "Invalid request body",
			Details: err.Error(),
		})
		return
	}

	validRatings := []float64{0.5, 1.0, 1.5, 2.0, 2.5, 3.0, 3.5, 4.0, 4.5, 5.0}
	isValid := false
	for _, valid := range validRatings {
		if req.Rating == valid {
			isValid = true
			break
		}
	}
	if !isValid {
		c.JSON(http.StatusBadRequest, models.Error{
			Code:    "BAD_REQUEST",
			Message: "Invalid rating value. Must be one of: 0.5, 1.0, 1.5, 2.0, 2.5, 3.0, 3.5, 4.0, 4.5, 5.0",
		})
		return
	}

	result, isUpdate, err := database.UpsertRating(title, raterID.(string), req.Rating)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to submit rating",
		})
		return
	}

	if result == nil {
		c.JSON(http.StatusNotFound, models.Error{
			Code:    "NOT_FOUND",
			Message: "Resource not found",
		})
		return
	}

	if isUpdate {
		c.JSON(http.StatusOK, result)
	} else {
		location := "/movies/" + title + "/ratings"
		c.Header("Location", location)
		c.JSON(http.StatusCreated, result)
	}
}

// GetRatingAggregate 获取评分聚合
func GetRatingAggregate(c *gin.Context) {
	title := c.Param("title")

	aggregate, err := database.GetRatingAggregate(title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to get rating aggregate",
		})
		return
	}

	if aggregate == nil {
		c.JSON(http.StatusNotFound, models.Error{
			Code:    "NOT_FOUND",
			Message: "Resource not found",
		})
		return
	}

	c.JSON(http.StatusOK, aggregate)
}
