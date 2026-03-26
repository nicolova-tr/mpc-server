package handler

import (
	"log"
	"net/http"

	"github.com/bnb-chain/tss-lib/v2/ecdsa/keygen"
	"github.com/gorilla/websocket"
	"github.com/nick/mpc-server/mpc"
	"github.com/nick/mpc-server/room"
)

type WSHandler struct {
	store     *room.Store
	preParams *keygen.LocalPreParams
}

var upgrader = websocket.Upgrader{}

func NewWSHandler(store *room.Store, preParams *keygen.LocalPreParams) *WSHandler {
	return &WSHandler{store, preParams}
}

// HandleJoin handles WS /room/join?id=<roomID>
func (h *WSHandler) HandleJoin(w http.ResponseWriter, r *http.Request) {
	// Step 1: Extract room ID from query params
	roomId := r.URL.Query().Get("roomId")
	if len(roomId) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Step 2: Look up the room — return 404 if not found
	existingRoom := h.store.Get(roomId)
	if existingRoom == nil {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}

	// Step 3: Validate room status is waiting — return 409 if already in progress
	if existingRoom.GetStatus() != room.StatusWaiting {
		http.Error(w, "room must be waiting", http.StatusConflict)
		return
	}

	// Step 4: Upgrade the HTTP connection to WebSocket

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	defer ws.Close()

	// Step 6: Create the Client, register it in the room
	client := &room.Client{
		Ws:     ws,
		RoomID: roomId,
	}
	existingRoom.AddClient(client)
	defer existingRoom.RemoveClient(client)

	// Step 7: If all 3 parties have joined, start the MPC protocol
	if client.PartyIndex == 2 {
		existingRoom.UpdateStatus(room.StatusInProgress)
		runner := mpc.NewRunner(existingRoom, h.preParams)
		// TODO: start keygen in a goroutine → go runner.StartKeygen()
		go runner.StartKeygen()
	}

	// Step 8: Read loop — decode incoming Envelope and forward to TSSIn
	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			break
		}

		// TODO: instead of broadcasting raw bytes, send msg to existingRoom.TSSIn
	}
}
