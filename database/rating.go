package database

import (
	"database/sql"
	"fmt"
	"movie-rating-api/models"
)

// UpsertRating 创建或更新评分（Upsert 语义）
func UpsertRating(movieTitle string, raterID string, rating float64) (*models.RatingResult, bool, error) {
	var exists bool
	err := DB.Get(&exists, "SELECT EXISTS(SELECT 1 FROM movies WHERE title = $1)", movieTitle)
	if err != nil {
		return nil, false, fmt.Errorf("failed to check movie existence: %w", err)
	}
	if !exists {
		return nil, false, nil 
	}

	var existingID int
	var existingRating float64
	err = DB.QueryRow(
		"SELECT id, rating FROM ratings WHERE movie_title = $1 AND rater_id = $2",
		movieTitle, raterID,
	).Scan(&existingID, &existingRating)

	isUpdate := err == nil

	if isUpdate {
		_, err = DB.Exec(
			"UPDATE ratings SET rating = $1, updated_at = CURRENT_TIMESTAMP WHERE movie_title = $2 AND rater_id = $3",
			rating, movieTitle, raterID,
		)
	} else {
		_, err = DB.Exec(
			"INSERT INTO ratings (movie_title, rater_id, rating) VALUES ($1, $2, $3)",
			movieTitle, raterID, rating,
		)
	}

	if err != nil {
		return nil, false, fmt.Errorf("failed to upsert rating: %w", err)
	}

	return &models.RatingResult{
		MovieTitle: movieTitle,
		RaterID:    raterID,
		Rating:     rating,
	}, isUpdate, nil
}

// GetRatingAggregate 获取评分聚合信息
func GetRatingAggregate(movieTitle string) (*models.RatingAggregate, error) {
	// 首先检查电影是否存在
	var exists bool
	err := DB.Get(&exists, "SELECT EXISTS(SELECT 1 FROM movies WHERE title = $1)", movieTitle)
	if err != nil {
		return nil, fmt.Errorf("failed to check movie existence: %w", err)
	}
	if !exists {
		return nil, nil // 电影不存在，返回 nil
	}

	var result struct {
		Average float64 `db:"average"`
		Count   int     `db:"count"`
	}

	err = DB.Get(&result,
		`SELECT 
			COALESCE(ROUND(AVG(rating)::numeric, 1), 0) as average,
			COUNT(*) as count
		FROM ratings 
		WHERE movie_title = $1`,
		movieTitle,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return &models.RatingAggregate{
				Average: 0,
				Count:   0,
			}, nil
		}
		return nil, fmt.Errorf("failed to get rating aggregate: %w", err)
	}

	return &models.RatingAggregate{
		Average: result.Average,
		Count:   result.Count,
	}, nil
}
