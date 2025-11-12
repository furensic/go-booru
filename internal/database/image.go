package database

import (
	"context"
	"database/sql"
	"time"
)

type ImageModel struct {
	DB *sql.DB
}

type Image struct {
	Id      int    `json:"id"`
	OwnerId int    `json:"owner_id" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Date    string `json:"date"` // add validation later. removed this for testing
	Uri     string `json:"image_uri"`
}

func (m *ImageModel) Get(id int) (*Image, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT * FROM Images WHERE id = $1"

	var image Image

	err := m.DB.QueryRowContext(ctx, query, id).Scan(&image.Id, &image.OwnerId, &image.Name, &image.Date, &image.Uri)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &image, nil
}

func (m *ImageModel) GetAll() ([]*Image, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT * FROM Images"

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	images := []*Image{}

	for rows.Next() {
		var image Image
		err := rows.Scan(&image.Id, &image.OwnerId, &image.Name, &image.Date, &image.Uri)
		if err != nil {
			return nil, err
		}

		images = append(images, &image)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return images, nil
}

func (m *ImageModel) Create(i *Image) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "INSERT INTO images (owner_id, name, date, image_uri) VALUES ($1, $2, $3, $4) RETURNING id"

	return m.DB.QueryRowContext(ctx, query, i.OwnerId, i.Name, i.Date, i.Uri).Scan(&i.Id)
}

func (m *ImageModel) Update(i *Image) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "UPDATE Images SET name = $1 WHERE ID = $2"

	_, err := m.DB.ExecContext(ctx, query, i.Name, i.Id)
	if err != nil {
		return err
	}

	return nil
}

func (m *ImageModel) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "DELETE FROM Images WHERE ID = $1"

	_, err := m.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	return nil
}
