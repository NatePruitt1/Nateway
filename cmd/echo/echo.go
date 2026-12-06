package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
)

var StatCode int64

func echoHandler(w http.ResponseWriter, r *http.Request) {
	// Dynamically captures and prints whatever path the user sent
	w.WriteHeader(int(StatCode))
}

func main() {
	// The "/" pattern catches all sub-paths (e.g., /users, /api/v1/test, etc.)
	if len(os.Args) > 1 {
		code, err := strconv.ParseInt(os.Args[1], 10, 64)
		StatCode = code
		if err != nil {
			panic(err)
		}
	} else {
		StatCode = 200
	}

	http.HandleFunc("/", echoHandler)

	log.Printf("Multi-path Echo server is running on %s responding with %d\n", os.Args[2], StatCode)
	log.Fatal(http.ListenAndServe(os.Args[2], nil))
}
