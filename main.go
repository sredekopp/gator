package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/sredekopp/go/gator/internal/config"
	"github.com/sredekopp/go/gator/internal/database"
)

type state struct {
	config  *config.Config
	queries *database.Queries
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	// Read .gatorconfig.json
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	// Establish connection to database
	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		log.Fatal(err)
	}

	// Create query wrappers
	queries := database.New(db)

	// Intialize program state
	programState := state{
		config:  &cfg,
		queries: queries,
	}

	// Register commands and handlers
	commands := commands{handlers: make(map[string]func(*state, command) error)}
	commands.register("register", handlerRegister)
	commands.register("login", handlerLogin)
	commands.register("users", handlerUsers)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("feeds", handlerFeeds)
	commands.register("agg", handlerAgg)
	commands.register("reset", handlerReset)

	// Run specified command
	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]
	err = commands.run(&programState, command{cmdName, cmdArgs})
	if err != nil {
		log.Fatalf("Error [%s]: %v\n", cmdName, err)
	}
}
