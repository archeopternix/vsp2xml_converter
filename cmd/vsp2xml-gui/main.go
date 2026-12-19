package main

import (
	"log"

	yui "github.com/archeopternix/goyui"
)

func main() {
	if err := run(yui.New()); err != nil {
		log.Fatal(err)
	}
}
