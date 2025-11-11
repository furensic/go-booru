package database

import "database/sql"

type ImageModel struct {
	DB *sql.DB
}

type ImagePost struct {
	Id      int    `json:"id"`
	OwnerId int    `json:"owner_id" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Date    string `json:"date" binding:"required, datetime=2006-01-02"`
}
