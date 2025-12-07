package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/sredekopp/go/gator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return errors.New("missing url")
	}
	url := cmd.args[0]

	fmt.Println("Looking up feed...")
	feed, err := s.queries.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	fmt.Println("Unfollowing feed...")
	s.queries.DeleteFeedFollows(context.Background(), database.DeleteFeedFollowsParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	fmt.Printf("'%s' removed\n", feed.Name)

	fmt.Println("Done.")
	return nil
}
