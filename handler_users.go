package main

import (
	"context"
	"fmt"
)

func handlerUsers(s *state, cmd command) error {
	// Get list of registered users
	fmt.Println("Getting users...")
	users, err := s.queries.GetUsers(context.Background())
	if err != nil {
		return err
	}

	if len(users) == 0 {
		fmt.Println("No registered users.")
		return nil
	}

	fmt.Println("Registerd users:")
	for _, user := range users {
		fmt.Printf("* %s", user.Name)
		if user.Name == s.config.CurrentUser {
			fmt.Print(" (current)")
		}
		fmt.Println()
	}

	return nil
}
