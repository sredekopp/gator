package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("missing username")
	}
	name := cmd.args[0]

	// Check if user exists
	fmt.Println("Getting user...")
	_, err := s.queries.GetUser(context.Background(), name)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("user not found: %s", name)
		}
		return err
	}

	fmt.Println("Setting current...")
	err = s.config.SetUser(name)
	if err != nil {
		return err
	}
	fmt.Printf("Current user is %s.\n", s.config.CurrentUser)

	fmt.Println("Done.")
	return nil
}
