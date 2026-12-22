package config

import (
	"encoding/json"
	"log"
	"os"
)

type Config struct {
	DbUrl 			  string `json:"db_url"`
	CurrentUserName   string `json:"current_user_name"`
}

func Read() Config {
	home, err := os.UserHomeDir()
    if err != nil {
        return Config{}
    }

	file, err := os.Open(home + "/.gatorconfig.json") // For read access.
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	var config Config

	json.NewDecoder(file).Decode(&config)

	return config
}

func (c *Config) SetUser(username string) {

	c.CurrentUserName = username
	c.DbUrl = "postgres://digiomar:@localhost:5432/gator?sslmode=disable"

	home, err := os.UserHomeDir()
    if err != nil {
        return
    }

	data, err := json.Marshal(c)
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(home+"/.gatorconfig.json", data, 0600); err != nil {
    	log.Fatal(err)
	}	

}