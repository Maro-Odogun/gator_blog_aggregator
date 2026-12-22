package main

import (
	"fmt"
	"os"

	"database/sql"

	"github.com/Maro-Odogun/gator/internal/database"

	"github.com/Maro-Odogun/gator/internal/config"
	_ "github.com/lib/pq"
)

type state struct {
    config *config.Config
	db *database.Queries
}


func main() {
	cfg := config.Read()
	dbURL := cfg.DbUrl
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Invalid URL")
		os.Exit(1)
	}

	// cfg.SetUser("maro")

	appState := state{config: &cfg, db: database.New(db)}
	commandsMap := commands{
    	commandsList: make(map[string]func(*state, command) error),
	}

	commandsMap.register("login", handlerLogin)
	commandsMap.register("reset", handlerReset)
	commandsMap.register("users", handlerUsers)
	commandsMap.register("register", handlerRegister)
	commandsMap.register("addfeed", middlewareLoggedIn(handlerAddfeed))
	commandsMap.register("agg", handlerAgg)
	commandsMap.register("feeds", handlerFeeds)
	commandsMap.register("follow", middlewareLoggedIn(handlerFollow))
	commandsMap.register("following", middlewareLoggedIn(handlerFollowing))
	commandsMap.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "command required")
		os.Exit(1)
	}

	newCommand := command{name: os.Args[1], args: os.Args[2:]}
	if err := commandsMap.run(&appState, newCommand); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	
}
