package room

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	Ws         *websocket.Conn
	RoomID     string
	PartyIndex int
}

func (c *Client) Write(message []byte) error {
	if err := c.Ws.WriteMessage(websocket.TextMessage, message); err != nil {
		return err
	}

	return nil
}
