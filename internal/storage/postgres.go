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
