package main

import (
	"fmt"

	"github.com/havokmoobii/isaac/internal/gio"
)

// convention is that method variables are the first letter of their type, 
// but there are going to be a TON of these and they are all cards so they are c

type isaac struct {
	stats cardStats
}

func (c *isaac) initialize() {
	c.stats.nameBase = "Isaac"
	c.stats.nameCurrent = c.stats.nameBase
	c.stats.healthBase = 2
	c.stats.healthCurrent = c.stats.healthBase
	c.stats.attackBase = 1
	c.stats.attackCurrent = c.stats.attackBase
	c.stats.charged = -1
}

func (c *isaac) read() {
	printCharacterStats(c.stats)
	gio.Println("Tap: Play an additional loot card this turn.")
	gio.Println("This can be done on any player's turn in response to any action.")
	gio.Println("Starting item: The D6\n")
}

func (c *isaac) getCardType() cardType {
	return CharacterCard
}

func (c *isaac) getStats() cardStats {
	return c.stats
}

func (c *isaac) modifyStats(changes cardStats) {
	if changes.charged == -1 {
		c.stats.charged = -1
	}
	if changes.charged == 1 {
		c.stats.charged = 1
	}
	if changes.attackable == -1 {
		c.stats.attackable = -1
	}
	if changes.attackable == 1 {
		c.stats.attackable = 1
	}
	c.stats.healthCurrent += changes.healthCurrent
	c.stats.rollCurrent += changes.rollCurrent
	c.stats.attackCurrent += changes.attackCurrent
	c.stats.damagePrevention += changes.damagePrevention
}

func (c *isaac) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	return triggeredAbility{}
}

// Implement only for character cards.

func (c *isaac) getStartingItem() card {
	return &theD6{}
}

// ------------------------------------------------------------------------------------------------

type theD6 struct {
	stats cardStats
}

func (c *theD6) initialize() {
	c.stats.nameBase = "The D6"
	c.stats.nameCurrent = c.stats.nameBase
	c.stats.charged = 1
}

func (c *theD6) read() {
	gio.Println(c.stats.nameCurrent)
	gio.Println("Tap: Choose a dice roll. It's controller rerolls it.")
	gio.Println("At the end of your turn, recharge this.")
	gio.Println("-Eternal-\n")
}

func (c *theD6) getCardType() cardType {
	return StartingCard
}

func (c *theD6) getStats() cardStats {
	return c.stats
}

func (c *theD6) modifyStats(changes cardStats) {
	return
}

func (c *theD6) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	if trig.kind == EndOfTurn {
		return triggeredAbility{
			 owner: c,
			 kind:  EndOfTurn,
		} 
	}

	return triggeredAbility{}
}


// Implement only for character cards.

func (c *theD6) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type maggy struct {
	stats cardStats
}

func (c *maggy) initialize() {
	c.stats.nameBase = "Maggy"
	c.stats.nameCurrent = c.stats.nameBase
	c.stats.healthBase = 2
	c.stats.healthCurrent = c.stats.healthBase
	c.stats.attackBase = 1
	c.stats.attackCurrent = c.stats.attackBase
	c.stats.charged = -1
}

func (c *maggy) read() {
	printCharacterStats(c.stats)
	gio.Println("Tap: Play an additional loot card this turn.")
	gio.Println("This can be done on any player's turn in response to any action.")
	gio.Println("Starting item: Yum Heart\n")
}

func (c *maggy) getCardType() cardType {
	return CharacterCard
}

func (c *maggy) getStats() cardStats {
	return c.stats
}

func (c *maggy) modifyStats(changes cardStats) {
	if changes.charged == -1 {
		c.stats.charged = -1
	}
	if changes.charged == 1 {
		c.stats.charged = 1
	}
	if changes.attackable == -1 {
		c.stats.attackable = -1
	}
	if changes.attackable == 1 {
		c.stats.attackable = 1
	}
	c.stats.healthCurrent += changes.healthCurrent
	c.stats.rollCurrent += changes.rollCurrent
	c.stats.attackCurrent += changes.attackCurrent
	c.stats.damagePrevention += changes.damagePrevention
}

func (c *maggy) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	return triggeredAbility{}
}

// Implement only for character cards.

func (c *maggy) getStartingItem() card {
	return &yumHeart{}
}

// ------------------------------------------------------------------------------------------------

type yumHeart struct {
	stats cardStats
}

func (c *yumHeart) initialize() {
	c.stats.nameBase = "Yum Heart"
	c.stats.nameCurrent = c.stats.nameBase
	c.stats.charged = 1
}

func (c *yumHeart) getCardType() cardType {
	return StartingCard
}

func (c *yumHeart) getStats() cardStats {
	return c.stats
}

func (c *yumHeart) read() {
	gio.Println(c.stats.nameCurrent)
	gio.Println("Tap: Choose a player or monster. Prevent the next instance of damage they would take this turn.")
	gio.Println("At the end of your turn, recharge this.")
	gio.Println("-Eternal-\n")
}

func (c *yumHeart) modifyStats(changes cardStats) {
	return
}

func (c *yumHeart) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	if trig.kind == EndOfTurn {
		return triggeredAbility{
			 owner: c,
			 kind:  EndOfTurn,
		} 
	}

	return triggeredAbility{}
}

// Implement only for character cards.

func (c *yumHeart) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type bigSpider struct {
	stats cardStats
}

func (c *bigSpider) initialize() {
	c.stats.nameBase = "Big Spider"
	c.stats.nameCurrent = c.stats.nameBase
	c.stats.healthBase = 3
	c.stats.healthCurrent = c.stats.healthBase
	c.stats.rollBase = 4
	c.stats.rollCurrent = c.stats.rollBase
	c.stats.attackBase = 1
	c.stats.attackCurrent = c.stats.attackBase
	c.stats.rewardBase = 1
	c.stats.rewardCurrent = c.stats.rewardBase
}

func (c *bigSpider) read() {
	printMonsterStats(c.stats)
	gio.Println("When this dies, the active player may attack the monster deck an additional time.")
	s := fmt.Sprintf("Reward: Loot %v\n", c.stats.rewardCurrent)
	gio.Println(s)
}

func (c *bigSpider) getCardType() cardType {
	return MonsterCard
}

func (c *bigSpider) getStats() cardStats {
	return c.stats
}

func (c *bigSpider) modifyStats(changes cardStats) {
	c.stats.healthCurrent += changes.healthCurrent
	c.stats.rollCurrent += changes.rollCurrent
	c.stats.attackCurrent += changes.attackCurrent
	c.stats.rewardCurrent += changes.rewardCurrent
	c.stats.damagePrevention += changes.damagePrevention
}

func (c *bigSpider) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	if trig.kind == OwnerDeath {
		return triggeredAbility{
			 owner: c,
			 kind:  OwnerDeath,
		} 
	}

	return triggeredAbility{}
}

// Implement only for character cards.

func (c *bigSpider) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type blackBony struct {
	stats cardStats
}

func (c *blackBony) initialize() {
	c.stats.nameBase = "Black Bony"
	c.stats.nameCurrent = c.stats.nameBase
	c.stats.healthBase = 3
	c.stats.healthCurrent = c.stats.healthBase
	c.stats.rollBase = 4
	c.stats.rollCurrent = c.stats.rollBase
	c.stats.attackBase = 1
	c.stats.attackCurrent = c.stats.attackBase
}

func (c *blackBony) read() {
	printMonsterStats(c.stats)
	gio.Println("When this dies, Deal 1 damage to the player who killed it.")
	gio.Println("Reward: Roll- Loot X\n")
}

func (c *blackBony) getCardType() cardType {
	return MonsterCard
}

func (c *blackBony) getStats() cardStats {
	return c.stats
}

func (c *blackBony) modifyStats(changes cardStats) {
	c.stats.healthCurrent += changes.healthCurrent
	c.stats.rollCurrent += changes.rollCurrent
	c.stats.attackCurrent += changes.attackCurrent
	c.stats.rewardCurrent += changes.rewardCurrent
	c.stats.damagePrevention += changes.damagePrevention
}

func (c *blackBony) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	if trig.kind == OwnerDeath {
		return triggeredAbility{
			 owner: c,
			 kind:  OwnerDeath,
			 sourceCard: trig.sourceCard,
		} 
	}

	return triggeredAbility{}
}

// Implement only for character cards.

func (c *blackBony) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type bellyButton struct {
	stats cardStats
}

func (c *bellyButton) initialize() {
	c.stats.nameBase = "Belly Button"
	c.stats.nameCurrent = c.stats.nameBase
}

func (c *bellyButton) read() {
	gio.Println(c.stats.nameBase)
	gio.Println("You may play an additional loot card on your turn.")
	gio.Println("Each time you take damage you may recharge your character.\n")
}

func (c *bellyButton) getCardType() cardType {
	return TreasureCard
}

func (c *bellyButton) getStats() cardStats {
	return c.stats
}

func (c *bellyButton) modifyStats(changes cardStats) {
	return
}

func (c *bellyButton) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	return triggeredAbility{}
}

// Implement only for character cards.

func (c *bellyButton) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type BobsBrain struct {
	stats cardStats
}

func (c *BobsBrain) initialize() {
	c.stats.nameBase = "Bob's Brain"
	c.stats.nameCurrent = c.stats.nameBase
}

func (c *BobsBrain) read() {
	gio.Println(c.stats.nameBase)
	gio.Println("Each time you declare an attack. Roll-")
	gio.Println("1-2: Deal 1 damage to a monster.")
	gio.Println("3-4: Deal 1 damage to a player.")
	gio.Println("5-6: Take 1 damage.\n")
}

func (c *BobsBrain) getCardType() cardType {
	return TreasureCard
}

func (c *BobsBrain) getStats() cardStats {
	return c.stats
}

func (c *BobsBrain) modifyStats(changes cardStats) {
	return
}

func (c *BobsBrain) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	return triggeredAbility{}
}

// Implement only for character cards.

func (c *BobsBrain) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type aPenny struct {
	stats cardStats
}

func (c *aPenny) initialize() {
	c.stats.nameBase = "A Penny!"
	c.stats.nameCurrent = c.stats.nameBase
}

func (c *aPenny) read() {
	gio.Println(c.stats.nameBase)
	gio.Println("Gain 1¢.\n")
}

func (c *aPenny) getCardType() cardType {
	return LootCard
}

func (c *aPenny) getStats() cardStats {
	return c.stats
}

func (c *aPenny) modifyStats(changes cardStats) {
	return
}

func (c *aPenny) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	return triggeredAbility{}
}

// Implement only for character cards.

func (c *aPenny) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type twoCents struct {
	stats cardStats
}

func (c *twoCents) initialize() {
	c.stats.nameBase = "2 Cents!"
	c.stats.nameCurrent = c.stats.nameBase
}

func (c *twoCents) read() {
	gio.Println(c.stats.nameBase)
	gio.Println("Gain 2¢.\n")
}

func (c *twoCents) getCardType() cardType {
	return LootCard
}

func (c *twoCents) getStats() cardStats {
	return c.stats
}

func (c *twoCents) modifyStats(changes cardStats) {
	return
}

func (c *twoCents) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	return triggeredAbility{}
}

// Implement only for character cards.

func (c *twoCents) getStartingItem() card {
	return nil
}

// ------------------------------------------------------------------------------------------------

type threeCents struct {
	stats cardStats
}

func (c *threeCents) initialize() {
	c.stats.nameBase = "3 Cents!"
	c.stats.nameCurrent = c.stats.nameBase
}

func (c *threeCents) read() {
	gio.Println(c.stats.nameBase)
	gio.Println("Gain 3¢.\n")
}

func (c *threeCents) getCardType() cardType {
	return LootCard
}

func (c *threeCents) getStats() cardStats {
	return c.stats
}

func (c *threeCents) modifyStats(changes cardStats) {
	return
}

func (c *threeCents) trigger(trig triggeredAbility, gameBoard *board) triggeredAbility {
	return triggeredAbility{}
}

// Implement only for character cards.

func (c *threeCents) getStartingItem() card {
	return nil
}