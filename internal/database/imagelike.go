package database

import "database/sql"

type ImageLikeModel struct {
	DB *sql.DB
}
type ImageLike struct {
	Id      int `json:"id"`
	UserId  int `json:"user_id"`
	ImageId int `json:"imagepost_id"`
}

func (m *ImageLikeModel) Create(i ImageLike) error {
	return nil
}
