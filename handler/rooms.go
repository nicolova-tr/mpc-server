package handler

import (
	"encoding/json"
	"net/http"

	"github.com/nick/mpc-server/room"
)

type CreateRoomRequest struct {
	Type   room.Type `json:"type"`
	TxHash string    `json:"tx_hash"`
}

type RoomsHandler struct {
	store *room.Store
}

func NewRoomsHandler(store *room.Store) *RoomsHandler {
	return &RoomsHandler{
		store,
	}
}

// CreateRoom handles POST /rooms
func (h *RoomsHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	// Step 1: Reject non-POST methods
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// Step 2: Decode the JSON request body into CreateRoomRequest
	var roomRequest CreateRoomRequest
	err := json.NewDecoder(r.Body).Decode(&roomRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Step 3: Validate room type — must be "keygen" or "signing"
	if roomRequest.Type != room.TypeKeygen && roomRequest.Type != room.TypeSigning {
		http.Error(w, "room type not available", http.StatusBadRequest)
		return
	}

	// Step 4: If signing, validate tx_hash is present and starts with "0x"
	if roomRequest.Type == room.TypeSigning {
		if !isTxHashValid(roomRequest.TxHash) {
			http.Error(w, "TxHash is invalid", http.StatusBadRequest)
			return
		}
	}

	// Step 5: Generate a random room ID
	// Step 6: Build the Room, add it to the store
	newRoom := room.NewRoom(h.store.GenerateRoomID(), string(roomRequest.Type), roomRequest.TxHash)
	h.store.Add(newRoom)

	// Step 7: Write JSON response with status 201
	roomJson, err := json.Marshal(&newRoom)
	if err != nil {
		http.Error(w, "could not parse room object", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(roomJson)
}

func isTxHashValid(sigHash string) bool {
	if len(sigHash) < 2 {
		return false
	}
	if sigHash[0:2] != "0x" {
		return false
	}

	return true
}
