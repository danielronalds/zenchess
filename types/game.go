package types

import (
	"crypto/rand"
	"encoding/base64"
	"time"
)

// A struct that represents an active game of chess
type Game struct {
	id           GameId
	PlayerWhite  Player
	PlayerBlack  Player
	Board        Chessboard
	IsWhitesTurn bool
	CreatedAt    time.Time
}

const IdLength = 10

// The id of a game, is a string
func (g Game) Id() GameId {
	return g.id
}

func (g Game) IsFull() bool {
	return g.PlayerWhite != nil && g.PlayerBlack != nil
}

// Whether the game is still ongoing, returns false if one of the players is in checkmate
func (g Game) IsInPlay() bool {
	// TODO: Write checkmate logic
	return true;
}

func (g Game) IsPlayerWhite(player Player) bool {
	return player == g.PlayerWhite
}

func (g Game) IsPlayersTurn(player Player) bool {
	// If they point to the same socket, then they're the white player
	return (g.IsWhitesTurn && g.IsPlayerWhite(player)) || (!g.IsWhitesTurn && !g.IsPlayerWhite(player))
}

// Creates a new game between two players
func NewGame(PlayerWhite Player, PlayerBlack Player) Game {
    buff := make([]byte, IdLength)
    rand.Read(buff)
	id := base64.StdEncoding.EncodeToString(buff)[:IdLength]

	startingBoard := [][]int{
		{BlackRookId, BlackKnightId, BlackBishopId, BlackQueenId, BlackKingId, BlackBishopId, BlackKnightId, BlackRookId},
		{BlackPawnId, BlackPawnId, BlackPawnId, BlackPawnId, BlackPawnId, BlackPawnId, BlackPawnId, BlackPawnId},
		{EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId},
		{EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId},
		{EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId},
		{EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId, EmptySquareId},
		{WhitePawnId, WhitePawnId, WhitePawnId, WhitePawnId, WhitePawnId, WhitePawnId, WhitePawnId, WhitePawnId},
		{WhiteRookId, WhiteKnightId, WhiteBishopId, WhiteQueenId, WhiteKingId, WhiteBishopId, WhiteKnightId, WhiteRookId},
	}

	return Game{
		id:           id,
		PlayerWhite:  PlayerWhite,
		PlayerBlack:  PlayerBlack,
		Board:        startingBoard,
		IsWhitesTurn: true,
		CreatedAt:    time.Time{},
	}
}
