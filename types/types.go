package types

import "github.com/gorilla/websocket"

// Integer representations of chess pieces
const EmptySquareId = 0
const WhiteKingId = 1
const WhiteQueenId = 2
const WhiteBishopId = 3
const WhiteKnightId = 4
const WhiteRookId = 5
const WhitePawnId = 6
const BlackKingId = 7
const BlackQueenId = 8
const BlackBishopId = 9
const BlackKnightId = 10
const BlackRookId = 11
const BlackPawnId = 12

type (
	// A type to represent a GameId, which is just a string
	GameId = string

	// The representation of the chessboard, which is an 8x8 grid of ints
	Chessboard = [][]int

	// Representation of a player
	Player = *websocket.Conn

	WebsocketAwaitingMoveRes struct {
		Board Chessboard `json:"board"` // The board after the move is done
		Move int `json:"move"` // Four digit int number in the format (x_old)(y_old)(x_new)(y_new), e.g 4143
	}
)

// Websockets events
const WebsocketConnected = "connected"
const WebsocketAwaitingOpponent = "awaiting_opponent"
const WebsocketAwaitingMove = "awaiting_move"
