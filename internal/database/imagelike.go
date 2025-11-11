package database

import "database/sql"

type ImageLikeModel struct {
	DB *sql.DB
}
type ImageLike struct {
	Id          int `json:"id"`
	UserId      int `json:"user_id"`
	ImagePostId int `json:"imagepost_id"`
}
