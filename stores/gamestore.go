package stores

import (
	"encoding/json"
	"sync"

	l "github.com/danielronalds/zenchess/logging"
	. "github.com/danielronalds/zenchess/types"
)

type GameStore struct {
	games map[GameId]Game
	// Empty games are games without both players
	emptyGames []GameId
	mutex sync.Mutex
}

var gamestore *GameStore

func GetGamestore() *GameStore {
	if gamestore == nil {
		l.Log("gamestore", "Game store created")
		gamestore = &GameStore{
			games:      make(map[GameId]Game),
			emptyGames: make([]GameId, 0),
		}
	}

	l.Log("gamestore", "Game store retrieved")
	return gamestore
}

func (gs *GameStore) gameExists(game Game) bool {
	_, ok := gs.games[game.Id()]
	return ok
}

// Gets a game from the game store with the given id, bool indicates whether the game eixits or not
func (gs *GameStore) GetGame(gameId GameId) (Game, bool) {
	game, ok := gs.games[gameId]
	return game, ok
}

func (gs *GameStore) SetGame(game Game) bool {
	gs.mutex.Lock() // Multiple sockets read from this at a time!
	defer gs.mutex.Unlock()

	if !gs.gameExists(game) {
		return false
	}
	gs.games[game.Id()] = game
	return true
}

// Returns false if the game already existed
func (gs *GameStore) AddGame(game Game) (Game, bool) {
	gs.mutex.Lock() // Multiple sockets read from this at a time!
	defer gs.mutex.Unlock()

	if gs.gameExists(game) {
		return game, false
	}

	if !game.IsFull() {
		gs.emptyGames = append(gs.emptyGames, game.Id())
	}

	gs.games[game.Id()] = game

	json, _ := json.Marshal(gs.games)
	l.Log("gamestore", string(json))


	return game, true
}

// Returns the first empty game from the queue, and removes it from the gamestores emptyGames slice
//
// Returns `false` if no empty games exists
func (gs *GameStore) PopEmptyGame() (Game, bool) {
	gs.mutex.Lock() // Multiple sockets read from this at a time!
	defer gs.mutex.Unlock()

	for _, v := range gs.games {
		if v.PlayerBlack == nil {
			return v, true
		}
	}

	return Game{}, false
}
