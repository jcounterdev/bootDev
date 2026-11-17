package	main

import (
	"fmt"

	"github.com/havokmoobii/isaac/internal/gio"
)

type game struct {
	numPlayers         int
	maxCents           int
	gameBoard          *board
	playWithRoomDeck   bool
	playWithBonusSouls bool
}

// Set up the game.
func (g *game) setup() {
	g.getNumPlayers()

	// Load in the cards being used. Just the base set for now.
	// Later can add in a menu for other sets and randomizer.
	g.gameBoard.loadCardsBaseSet(g.numPlayers)

	// Shuffle the Treasure, Loot, and Monster Decks. Also shuffle the Room Deck,
	// if you are playing with it. Set aside space for a discard zone next to each of these decks.
	shuffleDeck(g.gameBoard.treasureDeck)
	shuffleDeck(g.gameBoard.lootDeck)
	shuffleDeck(g.gameBoard.monsterDeck)
	if g.playWithRoomDeck {
		shuffleDeck(g.gameBoard.roomDeck)
	}

	//Decide on the number of ¢ in the game’s ¢ pool. This must be at least 100¢.
	g.gameBoard.getMaxCents()
	gio.Println("--------------------------------------------------\n")

	// Place the top two cards of the treasure deck face up next to it, forming two shop slots.
	// These are the starting shop items.
	g.gameBoard.expandShopSlot()
	g.gameBoard.expandShopSlot()
	gio.WaitForUser()

	// Place the top two cards of the Monster Deck face up next to it, forming two monster slots.
	// Place any event cards (monster cards without a stat block; see Card Types) put in these 
	// slots during setup on the bottom of the deck and replace them with the top card of the 
	// Monster Deck. Repeat this until both monster slots have monsters in them.
	buryEvent := true
	g.gameBoard.expandMonsterSlot(buryEvent)
	g.gameBoard.expandMonsterSlot(buryEvent)
	gio.WaitForUser()

	// If you are playing with the Room Deck, place the top card of the Room Deck next to it,
	// forming a room slot. That card will be the starting room.
	// NYI: Just doing the base set for now.

	// If you are playing with bonus souls, shuffle them, and pick 3 at random. Those 3 are the
	// active bonus souls for the game and are placed face-up next to the play area.
	// if g.playWithBonusSouls{
		// shuffleDeck(g.gameboard.bonusSoulDeck)
		// g.gameBoard.drawBonusSoul()
		// g.gameBoard.drawBonusSoul()
		// g.gameBoard.drawBonusSoul()
	// }

	// Deal a random character card to each player, as well as that character’s starting item card. 
	// Characters start the game deactivated (turned sideways). Starting items start the game charged 
	// (turned upright). Abilities that trigger at the start of the game trigger, for example Eden’s 
	// triggered ability. No one has priority here (see The Stack) and so these abilities will all 
	// resolve instantly.
	g.gameBoard.assignCharacters(g.numPlayers)
	gio.WaitForUser()
	g.gameBoard.checkForTriggers(triggeredAbility{
		kind: StartOfGame,
	})

	// Deal 3 loot cards and 3¢ to each player. Each player puts the loot cards in their hand.
	for playerNum, _ := range g.gameBoard.players {
		g.gameBoard.drawLoot(playerNum)
		g.gameBoard.drawLoot(playerNum)
		g.gameBoard.drawLoot(playerNum)
		g.gameBoard.gainCents(playerNum, 3)
	}
	gio.WaitForUser()

	// Finally, you must decide on the starting player: the saddest player goes first! You can 
	// also each roll a dice (lowest roll goes first!) or use any other fair method of randomization, 
	// if you prefer. The game then starts, with the starting player taking the first turn.
		// Idea: Make a joke quiz to determine player sadness factor? Roll off on a tie? Lol.
	g.gameBoard.getFirstPlayerByDiceRoll()
	gio.WaitForUser()
}

// Determine the number of players.
func (g *game) getNumPlayers() {
	prompt := "Enter the number of players"
	for g.numPlayers <= 1 || g.numPlayers > MAX_PLAYERS {
		g.numPlayers = gio.PromptForIntResp(prompt)

		if g.numPlayers <= 1 || g.numPlayers > MAX_PLAYERS {
			s := fmt.Sprintf("Invalid number of players. Must be between 2 and %v.\n", MAX_PLAYERS)
			gio.Println(s)
		}
	}
}

func (g *game) gameLoop() {
	g.gameBoard.round = 1
	g.gameBoard.activePlayer = g.gameBoard.firstPlayer
	for {
		g.takeTurn()
		gio.WaitForUser()
		g.gameBoard.activePlayer += 1
		if g.gameBoard.activePlayer >= len(g.gameBoard.players) {
			g.gameBoard.activePlayer = 0
		}
		if g.gameBoard.activePlayer == g.gameBoard.firstPlayer {
			g.gameBoard.round++
		}
	}
}

func (g *game) takeTurn() {
	s := fmt.Sprintf("Player %v's turn.\n", g.gameBoard.activePlayer + 1)
	gio.Println(s)
	g.rechargePhase()
	// Action Phase - when NOTHING ON THE STACK player can:
		// Declare an attack.
		// Declare a purchase.
		// End the Turn.
		// Priorty passes around after any of these are declared
	// End Phase
		// End of turn triggers. Priority passes after.
		// Discard down to max hand size (10 default).
		// Replace room prompt is monster died during turn.
		// All objects with HP heal. Players are no longer dead. 
			
		// Abilities and effects that last till end of turn end here.
	return
}

func (g *game) rechargePhase() {
	// Untap active players cards and objects controlled by the game.
	recharge := cardStats{
		charged: 1,
	}
	stats := g.gameBoard.players[g.gameBoard.activePlayer].character.getStats()
	if stats.charged == -1 {
		g.gameBoard.players[g.gameBoard.activePlayer].character.modifyStats(recharge)
		s := fmt.Sprintf("Player %v's %v has been recharged\n", g.gameBoard.activePlayer + 1, stats.nameCurrent)
		gio.Println(s)
	}
	stats = g.gameBoard.players[g.gameBoard.activePlayer].startingItem.getStats()
	if stats.charged == -1 {
		g.gameBoard.players[g.gameBoard.activePlayer].character.modifyStats(recharge)
		s := fmt.Sprintf("Player %v's %v has been recharged\n", g.gameBoard.activePlayer + 1, stats.nameCurrent)
		gio.Println(s)
	}
	for i, treasure := range g.gameBoard.players[g.gameBoard.activePlayer].treasures {
		stats = treasure.getStats()
		if stats.charged == -1 {
			g.gameBoard.players[g.gameBoard.activePlayer].treasures[i].modifyStats(recharge)
			s := fmt.Sprintf("Player %v's %v has been recharged\n", g.gameBoard.activePlayer + 1, stats.nameCurrent)
			gio.Println(s)
		}	
	}
	// I'm not seeing examples of objects controlled by the game needing recharged,
	// so note to self it goes here if it comes up.

	// Start of turn triggers. Priority passes after. 
	g.gameBoard.checkForTriggers(triggeredAbility{
		kind: StartOfTurn,
	})
	// Active player loots. Priority passes again.
}

// Below this line needs review

func chooseAnyPlayerOrMonster (prompt string, gameBoard *board) (target *card) {
	type targetList struct{
		kind  string
		index int
	}

	targets := []targetList{}
	s := ""

	for i, player := range gameBoard.players {
		targets = append(targets, targetList{
			kind:  "Player",
			index: i,
		})
		stats := player.character.getStats()
		s = fmt.Sprintf("%v. %s\n", len(targets), stats.nameCurrent)
		gio.Print(s)
	}
	for i, monster := range gameBoard.monsterDeck {
		targets = append(targets, targetList{
			kind:  "Monster",
			index: i,
		})
		stats := monster.getStats()
		s = fmt.Sprintf("%v. %s\n", len(targets), stats.nameCurrent)
		gio.Print(s)
	}
	var resp int

	for resp < 1 || resp > len(targets) {
		prompt := "Enter the number of your choice: "
		resp = gio.PromptForIntResp(prompt)
	}

	if targets[resp - 1].kind == "Player" {
		return &gameBoard.players[targets[resp - 1].index].character
	}
	if targets[resp - 1].kind == "Monster" {
		return &gameBoard.monsterDeck[targets[resp - 1].index]
	}

	return nil
}


// TODO: Change how players and monsters are listed. I'm thinking a list of struct with string for monster or player and int for index in their respective list
func chooseAnAttackablePlayerOrMonster (prompt string, gameBoard *board) (target *card) {
	type targetList struct{
		kind  string
		index int
	}

	gio.Println(prompt)

	targets := []targetList{}
	s := ""

	for i, player := range gameBoard.players {
		stats := player.character.getStats()
		if stats.rollBase > 0 {
			targets = append(targets, targetList{
				kind:  "Player",
				index: i,
			})
			s = fmt.Sprintf("%v. %s\n", len(targets), stats.nameCurrent)
			gio.Print(s)
		}
	}
	for i, monster := range gameBoard.monsterDeck {
		stats := monster.getStats()
		targets = append(targets, targetList{
			kind:  "Monster",
			index: i,
		})
		s = fmt.Sprintf("%v. %s\n", len(targets), stats.nameCurrent)
		gio.Print(s)
	}
	var resp int

	for resp < 1 || resp > len(targets) {
		prompt := "Enter the number of your choice: "
		resp = gio.PromptForIntResp(prompt)
	}

	if targets[resp - 1].kind == "Player" {
		return &gameBoard.players[targets[resp - 1].index].character
	}
	if targets[resp - 1].kind == "Monster" {
		return &gameBoard.monsterDeck[targets[resp - 1].index]
	}

	return nil
}