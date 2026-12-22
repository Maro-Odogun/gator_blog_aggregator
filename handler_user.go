package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/Maro-Odogun/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("arguments expected")
	}
	username := cmd.args[0]
	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
	s.config.SetUser(user.Name)
	fmt.Printf("%s user has been set", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("username expected")
	}
	username := cmd.args[0]
	params := database.CreateUserParams{Name:username, ID:uuid.New(), CreatedAt:time.Now(), UpdatedAt:time.Now()}
	user, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
	s.config.SetUser(user.Name)
	fmt.Printf("User Name: %s, User ID: %s\n", user.Name, user.ID)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	} else {
		fmt.Println("Entries Deleted")
	}
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	} else {
		for _, user := range users {
			if user.Name == s.config.CurrentUserName {
				fmt.Printf("* %s (current)\n", user.Name)
				continue
			}
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}


func handlerAgg(s *state, cmd command) error {
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	fmt.Print(feed)
	return nil
}

func handlerAddfeed(s *state, cmd command, user database.User) error {
	params := database.CreateFeedParams{Name:cmd.args[0], Url:cmd.args[1], UserID:user.ID, ID:uuid.New(), CreatedAt:time.Now(), UpdatedAt:time.Now()}
	feed, err := s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}

	feedFollowParams := database.CreateFeedFollowParams{FeedID:feed.ID, UserID:user.ID, ID:uuid.New(), CreatedAt:time.Now(), UpdatedAt:time.Now()}

	getFeedFollow, err := s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	fmt.Printf("Name: %s, Url: %s, Follow ID: %d", feed.Name, feed.Url, getFeedFollow.ID)
	return nil

}


func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	fmt.Print(feeds)
	return nil

}

func handlerFollow(s *state, cmd command, user database.User) error {
	getFeed, err := s.db.GetFeedRow(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	params := database.CreateFeedFollowParams{FeedID:getFeed.ID, UserID:user.ID, ID:uuid.New(), CreatedAt:time.Now(), UpdatedAt:time.Now()}

	getFeedFollow, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("Feed Name: %s, Current User: %s", getFeedFollow.FeedName, getFeedFollow.UserName)

	return nil

}

func handlerFollowing(s *state, cmd command, user database.User) error {
	getUserFeeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, feed := range getUserFeeds {
		fmt.Printf("%s", feed.FeedName)
	}

	return nil

}


func handlerUnfollow(s *state, cmd command, user database.User) error {
	getFeed, err := s.db.GetFeedRow(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	params := database.DeleteFeedFollowRecordParams{UserID:user.ID, FeedID:getFeed.ID}
	err_2 := s.db.DeleteFeedFollowRecord(context.Background(), params)
	if err_2 != nil {
		return err_2
	}

	return nil

}