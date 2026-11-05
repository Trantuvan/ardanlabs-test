package store

import (
	"context"

	"gitlab.com/trantuvan/ardanlabs-test/internal/model"
)

func (s *Store) CreateCustomer(ctx context.Context, u model.Customer) (model.Customer, error)

func (s *Store) GetCustomer(ctx context.Context, id int64) (model.Customer, error)
