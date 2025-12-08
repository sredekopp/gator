package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sredekopp/go/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) > 0 {
		num, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
		limit = num
	}
	fmt.Printf("Getting last %d posts...\n", limit)

	posts, err := s.queries.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	fmt.Println("------------------------")
	for _, post := range posts {
		fmt.Printf("Feed: %s\n", post.FeedName)
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("Url: %s\n", post.Url)
		fmt.Printf("Published: %v\n", post.PublishedAt)
		fmt.Println("------------------------")
	}

	return nil
}
