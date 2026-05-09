package storage

import (
	"bookmark_manager/internal/model"
	"database/sql"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func (p *PostgresStorage) Register(username, password string) error {
	_, err := p.db.Exec(
		"INSERT INTO users (username, password) VALUES ($1, $2)",
		username,
		password,
	)
	return err
}

func (p *PostgresStorage) GetUser(username string) (model.User, error) {
	var user model.User
	err := p.db.QueryRow(
		"SELECT id, username, password FROM users WHERE username = $1",
		username,
	).Scan(&user.ID, &user.Username, &user.Password)
	return user, err
}

func (p *PostgresStorage) CreateBookmark(userID int, url, title string) error {
	_, err := p.db.Exec(
		"INSERT INTO bookmarks (user_id, url, title) VALUES($1, $2, $3)",
		userID,
		url,
		title,
	)
	return err
}

func (p *PostgresStorage) GetBookmarks(userID int) ([]model.Bookmark, error) {
	var bookmarks []model.Bookmark

	rows, err := p.db.Query(
		"SELECT id, user_id, url, title FROM bookmarks WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return bookmarks, err
	}
	defer rows.Close()

	for rows.Next() {
		var bookmark model.Bookmark
		err := rows.Scan(&bookmark.ID, &bookmark.UserID, &bookmark.URL, &bookmark.Title)
		if err != nil {
			return bookmarks, err
		}
		bookmarks = append(bookmarks, bookmark)
	}
	if rows.Err() != nil {
		return []model.Bookmark{}, rows.Err()
	}
	return bookmarks, nil
}
