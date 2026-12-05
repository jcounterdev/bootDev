package main

import (
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/havokmoobii/peril/internal/gamelogic"
	"github.com/havokmoobii/peril/internal/routing"
	"github.com/havokmoobii/peril/internal/pubsub"
)

func handlerPause(gs *gamelogic.GameState, publishCh *amqp.Channel) func(routing.PlayingState) pubsub.AckType{
	return func(ps routing.PlayingState) pubsub.AckType {
		defer fmt.Print("> ")
		gs.HandlePause(ps)
		return pubsub.Ack
	}
}

func handlerMove(gs *gamelogic.GameState, publishCh *amqp.Channel) func(gamelogic.ArmyMove) pubsub.AckType {
	return func(move gamelogic.ArmyMove) pubsub.AckType {
		defer fmt.Print("> ")
		outcome := gs.HandleMove(move)
		switch outcome {
		case gamelogic.MoveOutcomeSamePlayer:
			return pubsub.NackDiscard
		case gamelogic.MoveOutComeSafe:
			return pubsub.Ack
		case gamelogic.MoveOutcomeMakeWar:
			err := pubsub.PublishJSON(
				publishCh,
				routing.ExchangePerilTopic,
				routing.WarRecognitionsPrefix + "." + gs.Player.Username,
				gamelogic.RecognitionOfWar{
					Attacker: move.Player,
					Defender: gs.GetPlayerSnap(),
					},
			)
			if err != nil {
				fmt.Printf("error: %s\n", err)
				return pubsub.NackRequeue
			}
			return pubsub.Ack
		default:
			return pubsub.NackDiscard
		}
	}
}

func handlerWar(gs *gamelogic.GameState, publishCh *amqp.Channel) func(gamelogic.RecognitionOfWar) pubsub.AckType{
	return func(rw gamelogic.RecognitionOfWar) pubsub.AckType {
		defer fmt.Print("> ")
		outcome, winner, loser := gs.HandleWar(rw)
		switch outcome {
		case gamelogic.WarOutcomeNotInvolved:
			fmt.Println("Not Involved")
			return pubsub.NackRequeue
		case gamelogic.WarOutcomeNoUnits:
			fmt.Println("No Units")
			return pubsub.NackDiscard
		case gamelogic.WarOutcomeOpponentWon:
			fmt.Println("Opponent Won")
			message := fmt.Sprintf("%v won a war against %v", winner, loser)
			err := publishGameLog(gs, publishCh, message)
			if err != nil {
				return pubsub.NackRequeue
			}
			return pubsub.Ack
		case gamelogic.WarOutcomeYouWon:
			fmt.Println("You Won")
			message := fmt.Sprintf("%v won a war against %v", winner, loser)
			err := publishGameLog(gs, publishCh, message)
			if err != nil {
				return pubsub.NackRequeue
			}
			return pubsub.Ack
		case gamelogic.WarOutcomeDraw:
			fmt.Println("Draw")
			message := fmt.Sprintf("A war between %v and %v resulted in a draw", winner, loser)
			err := publishGameLog(gs, publishCh, message)
			if err != nil {
				return pubsub.NackRequeue
			}
			return pubsub.Ack
		default:
			fmt.Println("error: Invalid war outcome.")
			return pubsub.NackDiscard
		}
	}
}

func publishGameLog(gs *gamelogic.GameState, publishCh *amqp.Channel, message string) error {
	err := pubsub.PublishGob(
				publishCh,
				routing.ExchangePerilTopic,
				routing.GameLogSlug + "." + gs.Player.Username,
				routing.GameLog{
					CurrentTime: time.Now(),
					Message: message,
					Username: gs.Player.Username,
					},
			)
	if err != nil { 
		fmt.Printf("error: %s\n", err)
	}
	return err
}