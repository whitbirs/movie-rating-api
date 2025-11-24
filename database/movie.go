package database

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"movie-rating-api/models"
	"strings"

	"github.com/google/uuid"
)

// CreateMovie 创建电影
func CreateMovie(m *models.MovieCreate) (*models.Movie, error) {
	id := "m_" + uuid.New().String()[:8]
	
	movie := &models.Movie{
		ID:          id,
		Title:       m.Title,
		ReleaseDate: m.ReleaseDate,
		Genre:       m.Genre,
		Distributor: m.Distributor,
		Budget:      m.Budget,
		MPARating:   m.MPARating,
	}

	query := `
		INSERT INTO movies (id, title, release_date, genre, distributor, budget, mpa_rating, box_office)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at, updated_at
	`

	err := DB.QueryRow(
		query,
		movie.ID,
		movie.Title,
		movie.ReleaseDate,
		movie.Genre,
		movie.Distributor,
		movie.Budget,
		movie.MPARating,
		movie.BoxOffice,
	).Scan(&movie.CreatedAt, &movie.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create movie: %w", err)
	}

	return movie, nil
}

// UpdateMovieBoxOffice 更新电影的票房信息
func UpdateMovieBoxOffice(title string, boxOffice *models.BoxOffice) error {
	query := `UPDATE movies SET box_office = $1, updated_at = CURRENT_TIMESTAMP WHERE title = $2`
	_, err := DB.Exec(query, boxOffice, title)
	return err
}

// GetMovieByTitle 根据标题获取电影
func GetMovieByTitle(title string) (*models.Movie, error) {
	var movie models.Movie
	query := `SELECT id, title, release_date, genre, distributor, budget, mpa_rating, box_office 
			  FROM movies WHERE title = $1`
	
	err := DB.Get(&movie, query, title)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get movie: %w", err)
	}
	return &movie, nil
}

// ListMovies 列出电影（支持搜索和分页）
func ListMovies(q, genre, distributor, mpaRating *string, year, budget *int, limit int, cursor *string) (*models.MoviePage, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if q != nil && *q != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(title) LIKE LOWER($%d)", argIndex))
		args = append(args, "%"+*q+"%")
		argIndex++
	}

	if genre != nil && *genre != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(genre) = LOWER($%d)", argIndex))
		args = append(args, *genre)
		argIndex++
	}

	if distributor != nil && *distributor != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(distributor) = LOWER($%d)", argIndex))
		args = append(args, *distributor)
		argIndex++
	}

	if mpaRating != nil && *mpaRating != "" {
		conditions = append(conditions, fmt.Sprintf("mpa_rating = $%d", argIndex))
		args = append(args, *mpaRating)
		argIndex++
	}

	if year != nil {
		conditions = append(conditions, fmt.Sprintf("EXTRACT(YEAR FROM release_date) = $%d", argIndex))
		args = append(args, *year)
		argIndex++
	}

	if budget != nil {
		conditions = append(conditions, fmt.Sprintf("budget <= $%d", argIndex))
		args = append(args, *budget)
		argIndex++
	}

	offset := 0
	if cursor != nil && *cursor != "" {
		decoded, err := base64.StdEncoding.DecodeString(*cursor)
		if err == nil {
			var cursorData map[string]interface{}
			if json.Unmarshal(decoded, &cursorData) == nil {
				if off, ok := cursorData["offset"].(float64); ok {
					offset = int(off)
				}
			}
		}
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT id, title, release_date, genre, distributor, budget, mpa_rating, box_office
		FROM movies
		%s
		ORDER BY id
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, limit+1, offset) 

	var movies []models.Movie
	err := DB.Select(&movies, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list movies: %w", err)
	}

	hasNext := len(movies) > limit
	if hasNext {
		movies = movies[:limit]
	}

	var nextCursor *string
	if hasNext {
		nextOffset := offset + limit
		cursorData := map[string]interface{}{
			"offset": nextOffset,
		}
		cursorJSON, _ := json.Marshal(cursorData)
		cursorStr := base64.StdEncoding.EncodeToString(cursorJSON)
		nextCursor = &cursorStr
	}

	return &models.MoviePage{
		Items:      movies,
		NextCursor: nextCursor,
	}, nil
}
