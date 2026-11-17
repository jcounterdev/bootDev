// Isaac card game that I will probably never finish. Main goal is just to see if I can implement the mechanics

// TODO: Implement function to determine trigger order. Make a function to get a trigger string based on type.
// Example Player 1's The D6 has been triggered by the end of turn!
// To handle players gaining and losing turns: Players can have a variable "TurnsNextRound" that defaults to 1
// if 0 on players turn: set to 1 and skip the turn. If greater than 1 at the end of turn: decrement and take another turn.
// Monster slots needs to be converted into a 2d array. expandMonsterSlot needs to be adjusted accordingly

package main

import (
	"math/rand"
	"time"
)

const MAX_PLAYERS = 10

func main() {
	rand.Seed(time.Now().UnixNano())

	gameCfg := game{
		gameBoard:          &board{},
		playWithRoomDeck:   false,
		playWithBonusSouls: true,
	}

	gameCfg.setup()
	gameCfg.gameLoop()

	return
}