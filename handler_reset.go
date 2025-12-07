package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	fmt.Println("Resetting database...")
	if err := s.queries.TruncateUsers(context.Background()); err != nil {
		return err
	}
	fmt.Println("Done.")

	return nil
}
