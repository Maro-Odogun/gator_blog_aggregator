package main

import "errors"

type command struct {
	name	string
	args	[]string
}

type commands struct {
	commandsList map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	if function, ok := c.commandsList[cmd.name]; ok {
		function(s, cmd)
		return nil
	} else {
		return errors.New("Command not present")
	}
}

func (c *commands) register(name string, f func(*state, command) error){
	c.commandsList[name] = f
}