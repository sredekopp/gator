package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sredekopp/go/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return errors.New("missing arguments: <name> <url>")
	}
	name := cmd.args[0]
	url := cmd.args[1]

	fmt.Println("Adding feed...")
	feed, err := s.queries.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Feed: %+v\n", feed)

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
	fmt.Printf("%s following '%s'.\n", follow.UserName, follow.FeedName)

	fmt.Println("Done.")
	return nil
}
