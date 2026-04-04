package store

import (
	"context"
	"database/sql"
)

type Storage struct {
	Posts interface {
		CreatePost(context.Context, *Post) error
		GetPostById(context.Context, int64) (*Post, error)
	}
	Users interface {
		CreateUser(context.Context, *User) error
		GetUsers(context.Context) ([]User, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Posts: &PostStore{db: db},
		Users: &UserStore{db: db},
	}
}
