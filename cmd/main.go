package main

import (
	"bookmark_manager/internal/service"
	"bookmark_manager/internal/storage"
	"database/sql"
	"net/http"

	_ "github.com/lib/pq"
)

func main() {
	connStr := "postgres://postgres:FxjtDPZZ@localhost:5432/bookmark-manager?sslmode=disable"
	db, _ := sql.Open("postgres", connStr)
	st := storage.NewPostgresStorage(db)
	s := service.NewService(st)
	_ = s
	http.ListenAndServe("/", nil)

}
