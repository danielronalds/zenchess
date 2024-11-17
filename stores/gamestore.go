package stores

import (
	. "github.com/danielronalds/zenchess/types"
)

type GameStore struct {
	games map[GameId]Game
	// Empty games are games without both players
	emptyGames []*Game
}

var gamestore *GameStore

func GetGamestore() *GameStore {
	if gamestore == nil {
		gamestore = &GameStore{
			games:      make(map[GameId]Game),
			emptyGames: make([]*Game, 0),
		}
	}

	return gamestore
}

func (gs GameStore) GetGame(gameId GameId) *Game {
	game, ok := gs.games[gameId]

	if ok {
		return &game
	}

	return nil
}

func (gs GameStore) AddGame(game Game) *Game {
	if gs.GetGame(game.Id()) != nil {
		return nil
	}

	gs.emptyGames = append(gs.emptyGames, &game)

	gs.games[game.Id()] = game

	return &game
}

// Returns the first empty game from the queue, and removes it from the gamestores emptyGames slice
func (gs GameStore) PopEmptyGame() *Game {
	if len(gs.emptyGames) == 0 {
		return nil;
	}

	head := gs.emptyGames[0]
	tail := gs.emptyGames[1:]

	gs.emptyGames = tail
	return head;
}
