package main

import (
	"fmt"
	"math/rand"

	"github.com/havokmoobii/isaac/internal/gio"
)

type board struct {
	centPool        int
	firstPlayer     int
	activePlayer    int
	round           int

	players         []*player
	theStack        []triggeredAbility

	treasureDeck    []card
	treasureDiscard []card
	shopItems       []card
	lootDeck        []card
	lootDiscard     []card
	monsterDeck     []card
	monsterDiscard  []card
	monsterSlots    []card
	roomDeck        []card
	roomDiscard     []card
	bonusSouls      []card

	// For setup.
	characters []card
	bonusSoulDeck []card
}

func (b *board) loadCardsBaseSet(numPlayers int) {
	// Load characters into a temporary deck.
	b.characters = []card{&isaac{}, &maggy{}, &maggy{}, &maggy{}, &maggy{}, &maggy{}, &maggy{}, &maggy{}, &maggy{}, &maggy{}}
	
	// Load in players and all cards.
	b.players = []*player{}
	b.treasureDeck = []card{&bellyButton{}, &BobsBrain{}, &bellyButton{}, &BobsBrain{}, &bellyButton{}, &BobsBrain{}}
	b.monsterDeck = []card{&bigSpider{}, &blackBony{}, &blackBony{}, &blackBony{}, &blackBony{}, &blackBony{}, &blackBony{}}
	b.lootDeck = []card{
		&aPenny{}, &aPenny{}, &twoCents{}, &twoCents{}, &twoCents{}, &twoCents{}, &twoCents{}, &twoCents{}, &threeCents{}, 
		&threeCents{}, &threeCents{}, &threeCents{}, &threeCents{}, &threeCents{}, &threeCents{}, &threeCents{}, &threeCents{}, 
		&threeCents{}, &threeCents{},
	}
	// NYI - No rooms in base set.
	// if b.playWithRoomDeck {}
	// if b.playWithBonusSouls {
		// NYI: Bonus souls NYI 
	// }

	// Initalize treasure cards.
	for _, treasure := range b.treasureDeck {
		treasure.initialize()
	}

	// Initialize monster cards.
	for _, monster := range b.monsterDeck {
		monster.initialize()
	}
	// Initialize loot cards.
	for _, loot := range b.lootDeck {
		loot.initialize()
	}
}

// Determine the maximum number of ¢.
func (b *board) getMaxCents() {
	prompt := "Enter the number of ¢ in the game's ¢ pool (Min 100, Max 999)"
	for b.centPool <= 99 || b.centPool > 999 {
		b.centPool = gio.PromptForIntResp(prompt)

		if b.centPool <= 99 || b.centPool > 999 {
			s := fmt.Sprintf("Invalid number of ¢. Must be between 100 and 999.\n")
			gio.Println(s)
		}
	}
}

// Randomly assign player's characters.
func (b *board) assignCharacters(numPlayers int) {
	for i := 0; i < numPlayers; i++ {
		s:= fmt.Sprintf("Player %v's character is...\n", i + 1)
		gio.Println(s)

		selection := rand.Intn(len(b.characters))

		b.players = append(b.players, &player{
			character: b.characters[selection],
		})
		b.characters = remove(b.characters, selection)

		b.players[i].character.initialize()
		b.players[i].character.read()
		b.players[i].startingItem = b.players[i].character.getStartingItem()
		b.players[i].startingItem.initialize()
		b.players[i].startingItem.read()
	}
}

func (b *board) getFirstPlayerByDiceRoll() {
	gio.Println("The player that rolls the lowest goes first.\n")

	playerRolls := make(map[int]int)

	s := ""
	lowest := 6
	for i := 0; i < len(b.players); i++ {
		s = fmt.Sprintf("Player %v rolls...\n", i + 1)
		gio.Println(s)

		result := rand.Intn(6) + 1
		playerRolls[i] = result
		s = fmt.Sprintf("%v\n", result)
		gio.Println(s)

		if result < lowest {
			lowest = result
		}
	}

	var remaining []int

	for player, roll := range playerRolls {
		if roll == lowest {
			remaining = append(remaining, player)
		}
	}

	if len(remaining) > 1 {
		b.getFirstPlayerTiebreaker(remaining)
		return
	}
	b.firstPlayer = remaining[0]
	s = fmt.Sprintf("Player %v will go first.\n", b.firstPlayer + 1)
	gio.Println(s)
}

func (b *board) getFirstPlayerTiebreaker(tiedPlayers []int) {
	gio.Println("Rerolling the tie...\n")

	playerRolls := make(map[int]int)

	s := ""
	lowest := 6
	for _, playerNum := range tiedPlayers {
		s = fmt.Sprintf("Player %v rolls...\n", playerNum + 1)
		gio.Println(s)

		result := rand.Intn(6) + 1
		playerRolls[playerNum] = result
		s = fmt.Sprintf("%v\n", result)
		gio.Println(s)

		if result < lowest {
			lowest = result
		}
	}

	var remaining []int

	for player, roll := range playerRolls {
		if roll == lowest {
			remaining = append(remaining, player)
		}
	}

	if len(remaining) > 1 {
		b.getFirstPlayerTiebreaker(remaining)
		return
	}
	b.firstPlayer = remaining[0]
	s = fmt.Sprintf("Player %v will go first.\n", b.firstPlayer + 1)
	gio.Println(s)
}

func (b *board) expandShopSlot() {
	// Shuffle discard into a new deck if empty.
	if len(b.treasureDeck) == 0 {
		b.treasureDeck, b.treasureDiscard = b.treasureDiscard, b.treasureDeck
		shuffleDeck(b.treasureDeck)
	}

	gio.Println("Drawing for a new shop slot...\n")
	b.shopItems = append(b.shopItems, b.treasureDeck[0])
	b.treasureDeck = remove(b.treasureDeck, 0)
	b.shopItems[len(b.shopItems) - 1].read()
}

func (b *board) expandMonsterSlot(buryEvent bool) {
	// Shuffle discard into a new deck if empty.
	if len(b.monsterDeck) == 0 {
		b.monsterDeck, b.monsterDiscard = b.monsterDiscard, b.monsterDeck
		shuffleDeck(b.monsterDeck)
	}

	for {
		gio.Println("Drawing for a new monster slot...\n")
		b.monsterSlots = append(b.monsterSlots, b.monsterDeck[0])
		b.monsterDeck = remove(b.monsterDeck, 0)
		b.monsterSlots[len(b.monsterSlots) - 1].read()
		if b.monsterSlots[len(b.monsterSlots) - 1].getCardType() != EventCard {
			break
		}

		// Play the event card before drawing again.
		if !buryEvent {
			// Declare the event
			// Check for response
			// Resolve the event
			b.monsterDiscard = append(b.monsterDiscard, b.monsterSlots[len(b.monsterSlots) - 1])
			b.monsterSlots = remove(b.monsterSlots, len(b.monsterSlots) - 1)
			continue
		}
		// Bury the event without it activating.
		gio.Println("Burying event card...\n")
		b.monsterDeck = append(b.monsterDeck, b.monsterSlots[len(b.monsterSlots) - 1])
		b.monsterSlots = remove(b.monsterSlots, len(b.monsterSlots) - 1)
	}
}

func (b *board) drawLoot(playerNum int) {
	// Shuffle discard into a new deck if empty.
	if len(b.lootDeck) == 0 {
		if len(b.lootDiscard) == 0 {
			s := fmt.Sprintf("Player %v cannot loot. Both the loot deck and discard pile are empty.\n", playerNum + 1)
			gio.Println(s)
			return
		}
		b.lootDeck, b.lootDiscard = b.lootDiscard, b.lootDeck
		shuffleDeck(b.lootDeck)
	}

	s := fmt.Sprintf("Player %v loots...\n", playerNum + 1)
	gio.Println(s)
	b.players[playerNum].hand = append(b.players[playerNum].hand, b.lootDeck[0])
	b.lootDeck = remove(b.lootDeck, 0)
	
	// Only read cards that the player draws.
	if playerNum == 0 {
		b.players[playerNum].hand[len(b.players[playerNum].hand) - 1].read()
	}
}

func (b *board) gainCents(playerNum int, numCents int) {
	s := ""
	if b.centPool < numCents {
		s = fmt.Sprintf("Player %v tried to gain %v¢, but there was not enough remaining in the pool.\n", playerNum + 1, numCents)
		gio.Println(s)
		numCents = b.centPool
	}
	s = fmt.Sprintf("Player %v gained %v¢.\n", playerNum + 1, numCents)
	gio.Println(s)
	b.players[playerNum].cents += numCents
	b.centPool -= numCents
}


// Maybe make a file for trigger related things?
func (b *board) checkForTriggers(trig triggeredAbility) {
	// If multiple abilities are triggered at the same time. The active player will first determine
	// the order of any triggers for objects controlled by the game, then their own, then the other players
	// can decide the order of thier triggers in turn order.
	var triggers []triggeredAbility

	// Check active player triggers.
	updatedTrig := b.players[b.activePlayer].character.trigger(trig, b)
	if updatedTrig.kind != DefaultTrigger {
		triggers = append(triggers, updatedTrig)
	}
	updatedTrig = b.players[b.activePlayer].startingItem.trigger(trig, b)
	if updatedTrig.kind != DefaultTrigger {
		triggers = append(triggers, updatedTrig)
	}
	for _, treasure := range b.players[b.activePlayer].treasures {
		updatedTrig = treasure.trigger(trig, b)
		if updatedTrig.kind != DefaultTrigger {
			triggers = append(triggers, updatedTrig)
		}
	}

	b.promptForTriggerOrder(&triggers, b.activePlayer)
	

	if trig.kind != StartOfGame {
		b.priorityPasses()
	}
}

func (b *board) promptForTriggerOrder (triggers *[]triggeredAbility, playerNum int) {
	return
}

func (b *board) priorityPasses() {
	return
}