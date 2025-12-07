package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sredekopp/go/gator/internal/database"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("missing username")
	}
	name := cmd.args[0]

	// Check if user exists
	fmt.Println("Checking registrations...")
	user, err := s.queries.GetUser(context.Background(), name)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil {
		return errors.New("user already registered")
	}

	// Create new user
	fmt.Println("Creating user...")
	user, err = s.queries.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	})
	if err != nil {
		return err
	}
	fmt.Printf("User: %v\n", user)

	// Set current user
	fmt.Println("Setting current...")
	s.config.SetUser(user.Name)
	fmt.Printf("Current user is %s.\n", user.Name)

	fmt.Println("Done.")
	return nil
}
