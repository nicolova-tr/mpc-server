package mpc

import (
	"crypto/elliptic"
	"errors"

	"github.com/bnb-chain/tss-lib/v2/ecdsa/keygen"
	"github.com/bnb-chain/tss-lib/v2/tss"
	"github.com/nick/mpc-server/room"
)

const TotalParties = 3
const Threshold = 2

// Runner bridges a tss-lib LocalParty with the WebSocket room.
// It owns Server 1's party (index 0), routes outgoing TSS messages
// to clients via the room, and feeds incoming messages into the party.
type Runner struct {
	room      *room.Room
	preParams *keygen.LocalPreParams
	partyID   *tss.PartyID
	partyIDs  tss.SortedPartyIDs
}

func NewRunner(r *room.Room, preParams *keygen.LocalPreParams) *Runner {
	sortedPartyIds := tss.GenerateTestPartyIDs(TotalParties)
	return &Runner{
		room:      r,
		partyIDs:  sortedPartyIds,
		partyID:   sortedPartyIds[0],
		preParams: preParams,
	}
}

// StartKeygen runs the keygen protocol for this room.
// It blocks until the protocol completes or fails.
func (r *Runner) StartKeygen() error {
	// Step 1: Build tss.Parameters using r.partyIDs, r.partyID, TotalParties, Threshold-1
	peerCtx := tss.NewPeerContext(r.partyIDs)
	tssParams := tss.NewParameters(elliptic.P224(), peerCtx, r.partyID, TotalParties, Threshold)
	if tssParams == nil {
		return errors.New("empty name")
	}
	// Step 2: Create out and end channels
	out := make(chan tss.Message)
	end := make(chan *keygen.LocalPartySaveData)

	// Step 3: Call keygen.NewLocalParty(params, out, end, *r.preParams)
	party := keygen.NewLocalParty(tssParams, out, end, *r.preParams)
	// Step 4: Call party.Start() in a goroutine
	go party.Start()

	// Step 5: Run the round loop
	saveData, err := r.runLoop(party, out, end)
	if err != nil {
		return err
	}

	// Step 6: Persist the result
	return SaveKeyData(saveData)
}

// runLoop drives the TSS round loop for the keygen protocol.
// It routes outgoing messages to WebSocket clients and feeds
// incoming messages from r.room.TSSIn into the party.
func (r *Runner) runLoop(party tss.Party, out <-chan tss.Message, end <-chan *keygen.LocalPartySaveData) (*keygen.LocalPartySaveData, error) {
	for {
		select {
		case msg := <-out:
			wireBytes, metadata, err := msg.WireBytes()
			if err != nil {
				return nil, err
			}

			if metadata.IsBroadcast {
				envelope := NewBroadcastEnvelope(metadata.From.Index, wireBytes)
				encodedEnvelope, err := envelope.Encode()
				if err != nil {
					return nil, err
				}

				if err := r.room.Broadcast(metadata.From.Index, encodedEnvelope); err != nil {
					return nil, err
				}
			} else {
				for _, to := range metadata.To {
					envelope := NewP2PEnvelope(metadata.From.Index, to.Index, wireBytes)
					encodedEnvelope, err := envelope.Encode()
					if err != nil {
						return nil, err
					}

					if err := r.room.SendTo(to.Index, encodedEnvelope); err != nil {
						return nil, err
					}
				}
			}

		case msg := <-r.room.TSSIn:
			decodedMessage, err := Decode(msg)
			if err != nil {
				return nil, err
			}

			fromParty := r.partyIDs[decodedMessage.From]
			_, err = party.UpdateFromBytes(decodedMessage.Data, fromParty, decodedMessage.IsBroadcast)
			if err != nil {
				return nil, err
			}

		case saveData := <-end:
			return saveData, nil
		}
	}
}

var _ = tss.Party(nil)
