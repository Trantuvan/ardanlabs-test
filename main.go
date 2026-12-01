package main

import (
	"context"
	"errors"
	"fmt"
)

type user struct {
	name  string
	likes int
}

type userStore struct {
	users []user
}

type userSearcher interface {
	userSearch(ctx context.Context, key string) ([]user, error)
}

type userSearchType func(context.Context, string) ([]user, error)

func (f userSearchType) userSearch(ctx context.Context, key string) ([]user, error) {
	return f(ctx, key)
}

func main() {
	store := userStore{
		users: make([]user, 0, 1),
	}

	store.users = append(store.users, user{name: "Alice"})
	addBob(&store)

	fmt.Println(len(store.users))    // 2
	fmt.Println(store.users[1].name) // Bob

	// tests := make(map[string]user, 2)
	// fmt.Printf("map %+v", tests)

	results, err := searchUser(context.Background(), "", userSearchType(store.searchBob))
	if err != nil {
		fmt.Printf("err: %v", err)
		return
	}
	fmt.Printf("results: %+v", results)
}

func addBob(store *userStore) {
	store.users = append(store.users, user{name: "Bob"})
}

func (u *userStore) searchBob(ctx context.Context, name string) ([]user, error) {
	for _, v := range u.users {
		if v.name == name {
			return u.users, nil
		}
	}
	return []user{}, errors.New("User not exist")
}

func searchUser(ctx context.Context, name string, userSearch userSearcher) ([]user, error) {
	return userSearch.userSearch(ctx, name)
}
