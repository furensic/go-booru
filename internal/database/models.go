package database

import "database/sql"

type Models struct {
	Users      UserModel
	Images     ImageModel
	ImageLikes ImageLikeModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Users:      UserModel{DB: db},
		Images:     ImageModel{DB: db},
		ImageLikes: ImageLikeModel{DB: db},
	}
}
