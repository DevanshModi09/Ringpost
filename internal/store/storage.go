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
		Create(context.Context, *User) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Posts: &PostStore{db},
		Users: &UserStore{db},
	}

}
