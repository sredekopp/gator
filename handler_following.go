package main

import (
	"context"
	"fmt"

	"github.com/sredekopp/go/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
	fmt.Println("Getting follows...")
	follows, err := s.queries.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	if len(follows) == 0 {
		fmt.Println("No feeds are being followed.")
		return nil
	}

	fmt.Printf("%s following:\n", user.Name)
	for _, follow := range follows {
		fmt.Printf(" - %s\n", follow.FeedName)
	}
	fmt.Println("Done.")

	return nil
}
