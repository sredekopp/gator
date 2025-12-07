package main

import (
	"context"
	"fmt"

	"github.com/sredekopp/go/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		fmt.Println("Getting current user...")
		user, err := s.queries.GetUser(context.Background(), s.config.CurrentUser)
		if err != nil {
			return err
		}
		err = handler(s, cmd, user)
		if err != nil {
			return err
		}

		return nil
	}
}
