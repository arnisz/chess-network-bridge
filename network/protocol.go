// network/protocol.go
package network

import (
	"encoding/json"
	"time"
)

type MessageType string

const (
	MsgTypeMove       MessageType = "move"
	MsgTypeNewGame    MessageType = "newgame"
	MsgTypeSync       MessageType = "sync"
	MsgTypePing       MessageType = "ping"
	MsgTypePong       MessageType = "pong"
	MsgTypeDisconnect MessageType = "disconnect"
)

type Message struct {
	Type      MessageType `json:"type"`
	Data      interface{} `json:"data"`
	GameID    string      `json:"gameId"`
	Timestamp time.Time   `json:"timestamp"`
}

type MoveData struct {
	Move string `json:"move"`
	FEN  string `json:"fen,omitempty"`
}

type NetworkHandler interface {
	Start() error
	Stop()
	SendMove(move string, fen string) error
	SendNewGame() error
	SetMoveHandler(handler func(string))
	SetNewGameHandler(handler func())
}

func NewMessage(msgType MessageType, data interface{}) *Message {
	return &Message{
		Type:      msgType,
		Data:      data,
		GameID:    "default",
		Timestamp: time.Now(),
	}
}

func (m *Message) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

func MessageFromJSON(data []byte) (*Message, error) {
	var msg Message
	err := json.Unmarshal(data, &msg)
	return &msg, err
}
