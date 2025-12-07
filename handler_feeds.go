package main

import (
	"context"
	"fmt"
)

func handlerFeeds(s *state, cmd command) error {
	// Get list of user feeds
	feeds, err := s.queries.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		fmt.Println("No user feeds.")
		return nil
	}

	fmt.Println("Registered feeds:")
	fmt.Println("------------------------")
	for _, feed := range feeds {
		fmt.Printf("name: %s\n", feed.Name)
		fmt.Printf("url: %s\n", feed.Url)
		fmt.Printf("owner: %s\n", feed.UserName)
		fmt.Println("------------------------")
	}
	fmt.Printf("Total feeds: %d\n", len(feeds))

	return nil
}
