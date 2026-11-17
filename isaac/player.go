package main

type entity interface {
	getName() string
	preventDamage()
}

type player struct {
	character        card
	startingItem     card
	hand             []card
	cents            int
	lootPlays        int
	treasures        []card
	//souls            []card
}

