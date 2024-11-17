package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	l "github.com/danielronalds/zenchess/logging"
	"github.com/danielronalds/zenchess/stores"
	. "github.com/danielronalds/zenchess/types"
	"github.com/gorilla/websocket"
)

type (
	WebsocketHandler struct{}
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

func (h WebsocketHandler) OpenWebsocket(w http.ResponseWriter, r *http.Request) {
	// Rough idea
	// Client joins
	// If they have an ID, join them to that game
	//     If they don't pop the top unstarted game, or create a new game
	// Loop:
	//     Send white the board
	//     Listen for whites move
	//     Verify Whites move
	//         Break if checkmate
	//     Send black the board
	//     Listen for blacks move
	//     Verify blacks move
	//         Break if checkmate

	player, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		l.Log("websocket", err.Error())
	}

	// FIXME: For now not bothering with ids
	gamestore := stores.GetGamestore()

	activeGame := gamestore.PopEmptyGame()
	if activeGame == nil {
		NewWebSocketMsg(WebsocketAwaitingOpponent, "Awaiting an opponent").Send(player)
		activeGame = gamestore.AddGame(NewGame(player, nil))
		for !activeGame.IsFull() {
			time.Sleep(50 * time.Millisecond)
		}
	}

	NewWebSocketMsg(WebsocketConnected, activeGame.Board).Send(player)

	for activeGame.IsInPlay() {
		for !activeGame.IsPlayersTurn(player) {
			time.Sleep(50 * time.Millisecond)
		}

		NewWebSocketMsg(WebsocketAwaitingMove, activeGame.Board).Send(player)

		res := ReadWebSocketMsg(player)

		var move WebsocketAwaitingMoveRes
		if err = json.Unmarshal(res.Data, &move); err != nil {
			l.Log("websocket", err.Error())
			continue
		}

		// FIXME: Run move verification
		activeGame.Board = move.Board
		activeGame.IsWhitesTurn = !activeGame.IsWhitesTurn
	}

}
