package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// Movie 电影实体
type Movie struct {
	ID          string     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	ReleaseDate string     `json:"releaseDate" db:"release_date"`
	Genre       string     `json:"genre" db:"genre"`
	Distributor *string    `json:"distributor,omitempty" db:"distributor"`
	Budget      *int64     `json:"budget,omitempty" db:"budget"`
	MPARating   *string    `json:"mpaRating,omitempty" db:"mpa_rating"`
	BoxOffice   *BoxOffice `json:"boxOffice,omitempty" db:"box_office"`
	CreatedAt   time.Time  `json:"-" db:"created_at"`
	UpdatedAt   time.Time  `json:"-" db:"updated_at"`
}

// MovieCreate 创建电影请求
type MovieCreate struct {
	Title       string  `json:"title" binding:"required,min=1"`
	ReleaseDate string  `json:"releaseDate" binding:"required"`
	Genre       string  `json:"genre" binding:"required"`
	Distributor *string `json:"distributor,omitempty"`
	Budget      *int64  `json:"budget,omitempty"`
	MPARating   *string `json:"mpaRating,omitempty"`
}

// BoxOffice 票房信息
type BoxOffice struct {
	Revenue     Revenue `json:"revenue"`
	Currency    string  `json:"currency"`
	Source      string  `json:"source"`
	LastUpdated string  `json:"lastUpdated"`
}

// Revenue 表收入信息
type Revenue struct {
	Worldwide         int64 `json:"worldwide"`
	OpeningWeekendUSA *int64 `json:"openingWeekendUSA,omitempty"`
}

// Value driver.Valuer 接口，存储
func (b *BoxOffice) Value() (driver.Value, error) {
	if b == nil {
		return nil, nil
	}
	return json.Marshal(b)
}

// Scan sql.Scanner 接口，读取
func (b *BoxOffice) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, b)
}
