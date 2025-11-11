# Go-Booru v0.0.0

API Backend for a booru style image board.

## Database tables

## Users table

| Column   | Description                                                     |
| :------- | :-------------------------------------------------------------- |
| id       | Primary key, auto-incremented, unique identifier for each user. |
| username | Unique and required, username of the user.                      |
| email    | Required, email of the user.                                    |
| password | Required, stored secretly, used for authentication.             |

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
