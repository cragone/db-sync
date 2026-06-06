package main

import (
	"errors"
	"flag"
	"log"
)

func main() {
	if err := ReadCommands(); err != nil {
		log.Fatal(err)
	}

	log.Println(string(DatabaseConfiguration))
}

func ReadCommands() error {
	flag.Parse()
	commands := flag.Args()
	if commands[0] != "from" {
		return errors.New("expect which db to pull from")
	}

	if commands[2] != "to" {
		return errors.New("expect which db to set to")
	}

	copyDB := commands[1]
	toDB := commands[3]

	if toDB == "prod" {
		return errors.New("can't overwrite prod")
	}
	log.Println("copying", copyDB, "to", toDB)

	return nil
}
