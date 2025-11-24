package models

// RatingSubmit 提交评分
type RatingSubmit struct {
	Rating float64 `json:"rating" binding:"required,min=0.5,max=5.0"`
}

// RatingResult 评分结果
type RatingResult struct {
	MovieTitle string  `json:"movieTitle"`
	RaterID    string  `json:"raterId"`
	Rating     float64 `json:"rating"`
}

// RatingAggregate 评分聚合结果
type RatingAggregate struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
}

// Rating 评分实体
type Rating struct {
	ID         int     `json:"id" db:"id"`
	MovieTitle string  `json:"movieTitle" db:"movie_title"`
	RaterID    string  `json:"raterId" db:"rater_id"`
	Rating     float64 `json:"rating" db:"rating"`
}
