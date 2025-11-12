# Go-Booru v0.0.0

API Backend for a booru style image board.

## Database tables

## Users table

| Column          | Description                                                     |
| :-------------- | :-------------------------------------------------------------- |
| id              | Primary key, auto-incremented, unique identifier for each user. |
| username        | Unique and required, username of the user.                      |
| email           | Required, email of the user.                                    |
| password        | Required, stored secretly, used for authentication.             |
| date_registered | Required, registration date of the user.                        |
| biography       | Customizable biography text for each user. Can be blank         |

## ImagePosts table

| Column   | Description                                                  |
| :------- | :----------------------------------------------------------- |
| id       | Primary key, auto-incremented, unique identifier for a post. |
| owner_id | Foreign key referencing `users`, links an event to a user.   |
| name     | The name of the post.                                        |
| date     | Required, the date when this image was uploaded.             |

## ImageLikes table

| Column       | Description                                                               |
| :----------- | :------------------------------------------------------------------------ |
| id           | Primary key, auto-incremented, unique identifier for each ImageLike.      |
| user_id      | Foreign key referencing `users`, links an ImageLike to a user.            |
| imagepost_id | Foreign key referencing `imageposts`, links an ImageLike to an ImagePost. |

## Stuff i would like to add

- Integrate Swagger, or some other documentation tool into my project so i dont need to manually create a Hoppscotch Collection
- Try to correct the Makefile to run:
  - create a new migration with migrate create -ext sql -dir ./cmd/migrate/migrations -seq
  - air server from ~/go/bin/air, or add it to path. done
  - go run cmd/migrate/main.go up / down. done
  - sqlite3 data.db. done
  - Delete data.db. done
- Username history table
- Comment endpoints for auto doc

## How to store images

Unsure about how to store uploaded images.

- Store inside the project root in a media folder (not preferred)
- Use some other technology to store images. e.g MongoDB (which could also help reduce SQL lookup times for likes/comments on a given image, need to test this though)
- S3 Bucket/Minio block storage, could be a seperate driver that would be toggled on or off in the application configuration
