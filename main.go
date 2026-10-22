package main

import "fmt"

type user struct {
	name  string
	likes int
}

type userStore struct {
	users []user
}

func main() {
	store := userStore{
		users: make([]user, 0, 1),
	}

	store.users = append(store.users, user{name: "Alice"})
	addBob(&store)

	fmt.Println(len(store.users))    // 2
	fmt.Println(store.users[1].name) // Bob

	tests := make(map[string]user, 2)
	fmt.Printf("map %+v", tests)
}

func addBob(store *userStore) {
	store.users = append(store.users, user{name: "Bob"})
}
