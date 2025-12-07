package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sredekopp/go/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return errors.New("missing url")
	}
	url := cmd.args[0]

	// Find Feed
	fmt.Println("Getting feed...")
	feed, err := s.queries.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	fmt.Println("Following feed...")
	follow, err := s.queries.CreateFeedFollows(context.Background(), database.CreateFeedFollowsParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("%s following '%s'\n", follow.UserName, follow.FeedName)

	fmt.Println("Done.")
	return nil
}
