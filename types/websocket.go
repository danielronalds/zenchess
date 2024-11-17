package types

import (
	"fmt"

	l "github.com/danielronalds/zenchess/logging"
)

type (
	WebSocketMsg struct {
		Name string `json:"name"`
		Data any    `json:"data"`
	}

	WebSocketRes struct {
		Name string `json:"name"`
		Data []byte `json:"data"`
	}
)

func NewWebSocketMsg(name string, data any) WebSocketMsg {
	return WebSocketMsg{name, data}
}

func (msg WebSocketMsg) Send(player Player) {
	player.WriteJSON(msg)
}

func ReadWebSocketMsg(player Player) *WebSocketRes {
	var msg WebSocketRes

	// FIXME: this should probably pass the error onto the caller...
	if err := player.ReadJSON(&msg); err != nil {
		l.Log("websocket", fmt.Sprintf("Failed to read json message: %v", err.Error()))
		return nil
	}

	return &msg
}
