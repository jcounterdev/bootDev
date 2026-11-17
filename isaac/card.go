package main

import (
	"fmt"
	"math/rand"

	"github.com/havokmoobii/isaac/internal/gio"
)

type cardType int

const (
	CharacterCard cardType = iota
	StartingCard
	TreasureCard
	LootCard
	TrinketCard
	MonsterCard
	EventCard
	RoomCard
)

type cardStats struct {
	nameBase		 string
	nameCurrent      string
	owner            int
	charged          int
	attackable       int
	healthBase       int
	healthCurrent    int
	rollBase         int
	rollCurrent		 int
	attackBase       int
	attackCurrent    int
	rewardBase       int
	rewardCurrent    int
	damagePrevention int
}

type card interface {
	// Initialize the card with default values.
	initialize()

	// Prints card text.
	read()

	// Get card type.
	getCardType() cardType

	// Get card stats.
	getStats() cardStats

	// Change card stats based on modifiers.
	modifyStats(changes cardStats)

	// Will probably need a setStats function for more specific effects.
	// setStats(changes cardStats) // Yo actually nevermind. Instead we can have
	// a variable on modify stats that makes it set or modify. Can also abstract out
	// the logic for different card types.

	// Check for triggers and put them on the stack
	trigger(trig triggeredAbility, gameboard *board) triggeredAbility

	// resolve the given trigger
	// resolve(trig triggeredAbility)

	// Implement for characters only.

	// Get Starting Item.
	getStartingItem() card
}

// Remove a card from a slice.
func remove(slice []card, index int) []card {
	return append(slice[:index], slice[index+1:]...)
}

// Shuffle deck(slice) of cards.
func shuffleDeck(slice []card) {
	// rand.Shuffle swaps elements randomly
	rand.Shuffle(len(slice), func(i, j int) {
		slice[i], slice[j] = slice[j], slice[i]
	})
}

type triggerType int

const (
	DefaultTrigger triggerType = iota
	StartOfGame
	StartOfTurn
	Roll1
	Roll2
	Roll3
	Roll4
	Roll5
	Roll6
	CombatRoll1
	CombatRoll2
	CombatRoll3
	CombatRoll4
	CombatRoll5
	CombatRoll6
	OwnerDeath
	EndOfTurn
)

type triggeredAbility struct {
	owner      card
	kind       triggerType
	targets    []card
	sourceCard card
	sourceRoll int
}

// Below this line needs review.

func printMonsterStats(stats cardStats) {
	gio.Println(stats.nameCurrent)
	s := fmt.Sprintf("Health: %v\n", stats.healthCurrent)
	gio.Print(s)
	if stats.rollCurrent == 6 {
		s = fmt.Sprintf("Roll to hit: %v\n", stats.rollCurrent)
	} else {
		s = fmt.Sprintf("Roll to hit: %v+\n", stats.rollCurrent)
	}
	gio.Print(s)
	s = fmt.Sprintf("Attack: %v\n", stats.attackCurrent)
	gio.Print(s)
}

func printCharacterStats(stats cardStats) {
	gio.Println(stats.nameCurrent)
	s := fmt.Sprintf("Health: %v\n", stats.healthCurrent)
	gio.Print(s)
	if stats.rollBase > 0 {
		if stats.rollCurrent == 6 {
			s = fmt.Sprintf("Roll to hit: %v\n", stats.rollCurrent)
		} else {
			s = fmt.Sprintf("Roll to hit: %v+\n", stats.rollCurrent)
		}
		gio.Print(s)
	}
	s = fmt.Sprintf("Attack: %v\n", stats.attackCurrent)
	gio.Print(s)
}