package service

import (
	"bookmark_manager/internal/model"
	"bookmark_manager/internal/storage"
)

type Service struct {
	st storage.PostgresStorage
}

func NewService(st *storage.PostgresStorage) *Service {
	return &Service{st: *st}
}

type Storage interface {
	Login(username, password string) (model.User, error)
	Register(username, password string) error

	CreateBookmark(userID int, url, title string) error
	GetBookmarks(userID int) ([]model.Bookmark, error)
}
