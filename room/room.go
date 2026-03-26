package room

import (
	"log"
	"math/rand"
	"strconv"
	"sync"
	"time"
)

// Step 1: Define the two operation types using a typed string constant
// Hint: `type Type string` gives you type safety over plain strings
type Type string

const (
	TypeKeygen  Type = "keygen"
	TypeSigning Type = "signing"
)

// Step 2: Define room lifecycle statuses
type Status string

const (
	StatusWaiting    Status = "waiting"     // parties not yet joined
	StatusInProgress Status = "in_progress" // MPC rounds running
	StatusDone       Status = "done"
	StatusFailed     Status = "failed"
)

// Step 3: Define the Room struct
// Hint: TxHash is only relevant for signing rooms — use omitempty
type Room struct {
	ID        string    `json:"id"`
	Type      Type      `json:"type"`
	Status    Status    `json:"status"`
	TxHash    string    `json:"tx_hash,omitempty"`
	CreatedAt time.Time `json:"created_at"`

	clients map[int]*Client
	mu      sync.RWMutex

	// TSSIn receives raw Envelope bytes from WebSocket clients,
	// forwarded to the Runner when the protocol is in progress.
	TSSIn chan []byte
}

func NewRoom(roomID string, roomType string, txHash string) *Room {
	return &Room{
		ID:        roomID,
		Type:      Type(roomType),
		Status:    StatusWaiting,
		TxHash:    txHash,
		CreatedAt: time.Now(),
		clients:   make(map[int]*Client),
		TSSIn:     make(chan []byte, 32),
	}
}

func (r *Room) AddClient(c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := len(r.clients)
	r.clients[id] = c
	r.clients[id].PartyIndex = id
}

func (r *Room) GetStatus() Status {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Status
}

func (r *Room) RemoveClient(c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.clients, c.PartyIndex)
}

func (r *Room) UpdateStatus(newStatus Status) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Status = newStatus
	log.Println(r.Status)
}

func (r *Room) Broadcast(senderIndex int, message []byte) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.clients {
		if c.PartyIndex != senderIndex {
			if err := c.Write(message); err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *Room) SendTo(partyIndex int, msg []byte) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.clients {
		if c.PartyIndex == partyIndex {
			if err := c.Write(msg); err != nil {
				return err
			}
		}
	}

	return nil
}

// Step 4: Define an in-memory store backed by a map
type Store struct {
	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewStore() *Store {
	return &Store{rooms: make(map[string]*Room)}
}

func (s *Store) Add(room *Room) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rooms[room.ID] = room
}

func (s *Store) Get(id string) *Room {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rooms[id]
}

func (s *Store) GenerateRoomID() string {
	for {
		id := strconv.Itoa(rand.Intn(100_000))
		if s.Get(id) == nil {
			return id
		}
	}
}
