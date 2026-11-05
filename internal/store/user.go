package store

import (
	"context"

	"gitlab.com/trantuvan/ardanlabs-test/internal/model"
)

func (s *Store) CreateUser(ctx context.Context, u model.User) (model.User, error)

func (s *Store) GetUser(ctx context.Context, id int64) (model.User, error)
