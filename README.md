# Go-Booru

please refer to [go-booru.md](go-booru.md) for now.

## Project structure

| directory         | description                                                                                         |
| :---------------- | :-------------------------------------------------------------------------------------------------- |
| cmd               | -                                                                                                   |
| cmd/api           | main service entry, creates http handlers, hooks routes, injects config, contains handler functions |
| cmd/migrate       | contains database migration files                                                                   |
| docs              | auto generated swagger docs                                                                         |
| internal          | -                                                                                                   |
| internal/database | contains models and methods to communicate with SQLite DB                                           |
| internal/env      | Helper methods to load environment variables                                                        |
