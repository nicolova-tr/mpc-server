package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/nick/mpc-server/handler"
	"github.com/nick/mpc-server/room"
	"github.com/nick/mpc-server/tss-lib/ecdsa/keygen"
)

func main() {
	// TODO: generate pre-params on startup (keygen.GeneratePreParams)
	//       and pass them to NewWSHandler
	localPreparams, err := keygen.GeneratePreParams(time.Duration(30) * time.Second)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("LocalPreParams generated")

	// Step 1: Create the store
	store := room.NewStore()

	// Step 2: Create the handler
	roomsHandler := handler.NewRoomsHandler(store)

	// Step 3: Register the route
	mux := http.NewServeMux()
	mux.HandleFunc("/room/generate", roomsHandler.CreateRoom)

	// TODO: create WSHandler and register GET /room/join -> wsHandler.HandleJoin
	wsHandler := handler.NewWSHandler(store, localPreparams)
	mux.HandleFunc("/room/join", wsHandler.HandleJoin)

	// Step 4: Start listening
	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
