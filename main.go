package main

import (
	"errors"
	"fmt"
)

// App error store error in nth state
type AppError struct {
	State int
}

// Implement Error interface
// for ptr AppError
func (c *AppError) Error() string {
	return fmt.Sprintf("App Error, State: %d", c.State)
}

// Iterate through error chain. Calling `errors.Unwrap()` to return root error.
func Cause(err error) error {
	root := err

	for {
		if err = errors.Unwrap(err); err == nil {
			return root
		}
		root = err
	}
}

func firstCall(i int) error {
	if err := secondCall(i); err != nil {
		return fmt.Errorf("secondCall(%d): %w", i, err)
	}
	return nil
}

func secondCall(i int) error {
	return &AppError{99}
}

func main() {
	if err := firstCall(10); err != nil {
		if _, ok := errors.AsType[*AppError](err); ok {
			fmt.Println("As says it is an AppError")
		}

		switch v := Cause(err).(type) {
		case *AppError:
			fmt.Println("Custom App Error:", v.State)
		default:
			fmt.Println("Default Error")
		}

		fmt.Printf("%v\n", err)
	}
}
