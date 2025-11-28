package main

import (
	"log"
)

func main() {
	server := NewServer(Config{})
	log.Fatal(server.Listen())
}

// !IMPORTANT
// RFC 9110: https://datatracker.ietf.org/doc/html/rfc9110
// RFC 9112: https://datatracker.ietf.org/doc/html/rfc9112
