package store

import (
	"context"
	"database/sql"

	"github.com/devanshmodi09/Ringpost/internal/model"
)

type Storage struct {
	Posts interface {
		Create(context.Context, *model.Post) error
	}
	Users interface {
		Create(context.Context) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Posts: &PostsStore{db},
		Users: &UserStore{db},
	}

}
