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

	ConnectMessage struct {
		Board Chessboard `json:"board"`
		IsWhite bool `json:"isWhite"`
	}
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
		l.Log("websocket error", err.Error())
	}

	// FIXME: For now not bothering with ids
	gamestore := stores.GetGamestore()

	activeGame, gameExists := gamestore.PopEmptyGame()
	if !gameExists {
		NewWebSocketMsg(WebsocketAwaitingOpponent, "Awaiting an opponent").Send(player)
		createdGame, _ := gamestore.AddGame(NewGame(player, nil))

		activeGame, _ = gamestore.GetGame(createdGame.Id())

		for !activeGame.IsFull() {
			// FIXME: This doesn't recognise that there is a new player
			//        Perhaps operations on the store should be 
			//        functionally pure, with get and set methods?
			//        Each check, we freshly get from the gamestore, 
			//        which should solve this issue?
			time.Sleep(500 * time.Millisecond)
			l.Log("websocket", "Awaiting opponent")
			activeGame, _ = gamestore.GetGame(createdGame.Id())
		}
	}

	activeGame.PlayerBlack = player
	gamestore.SetGame(activeGame)

	l.Log("websocket", "Sending board to player")
	NewWebSocketMsg(WebsocketConnected, ConnectMessage {
		Board: activeGame.Board,
		IsWhite: activeGame.IsPlayerWhite(player),
	}).Send(player)

	for activeGame.IsInPlay() {
		for !activeGame.IsPlayersTurn(player) {
			time.Sleep(50 * time.Millisecond)
			activeGame, _ = gamestore.GetGame(activeGame.Id())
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
		gamestore.SetGame(activeGame)
	}

}
