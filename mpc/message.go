package mpc

import (
	"encoding/json"
	"errors"
)

// Envelope wraps a tss-lib wire message for WebSocket transport.
// It carries the routing metadata needed to deliver messages between parties.
type Envelope struct {
	From        int    `json:"from"`
	To          int    `json:"to"`
	IsBroadcast bool   `json:"is_broadcast"`
	Data        []byte `json:"data"`
}

// TODO: NewBroadcastEnvelope(from int, data []byte) *Envelope
func NewBroadcastEnvelope(from int, data []byte) *Envelope {
	return &Envelope{
		From:        from,
		Data:        data,
		IsBroadcast: true,
	}
}

// TODO: NewP2PEnvelope(from, to int, data []byte) *Envelope
func NewP2PEnvelope(from, to int, data []byte) *Envelope {
	return &Envelope{
		From:        from,
		To:          to,
		Data:        data,
		IsBroadcast: false,
	}
}

func (e *Envelope) Encode() ([]byte, error) {
	res, err := json.Marshal(e)
	if err != nil {
		return nil, errors.New("empty name")
	}

	return res, nil
}

func Decode(raw []byte) (*Envelope, error) {
	var env Envelope
	err := json.Unmarshal(raw, &env)
	if err != nil {
		return nil, errors.New("empty name")
	}

	return &env, nil
}
