// Command migrate applies the embedded database migrations to a SQLite file.
//
//	migrate /path/to/jukebox.db
package main

import (
	"context"
	"log"
	"os"

	"github.com/nathanverse/nnn_jukebox/backend/db"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("usage: migrate DATABASE_PATH")
	}

	fsys, err := db.Migrations()
	if err != nil {
		log.Fatal(err)
	}
	res, err := db.Up(context.Background(), os.Args[1], fsys)
	if err != nil {
		log.Fatal(err)
	}

	for _, name := range res.Applied {
		log.Printf("applied %s", name)
	}
	log.Printf("%d applied, database version %d", len(res.Applied), res.Version)
}
