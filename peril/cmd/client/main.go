package main

import (
	"fmt"
	"log"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/havokmoobii/peril/internal/gamelogic"
	"github.com/havokmoobii/peril/internal/routing"
	"github.com/havokmoobii/peril/internal/pubsub"
)

func main() {
	fmt.Println("Starting Peril client...")
	rabbitConnString := "amqp://guest:guest@localhost:5672/"	
	
	conn, err := amqp.Dial(rabbitConnString)
	if err != nil {
		log.Fatalf("Could not connect to RabbitMQ: %v", err)
	}
	defer conn.Close()
	fmt.Println("Peril game client connected to RabbitMQ!")

	publishCh, err := conn.Channel()
	if err != nil {
		log.Fatalf("Could not open channel: %v", err)
	}

	username, err := gamelogic.ClientWelcome()
	if err != nil {
		log.Fatalf("Could not get username: %v", err)
	}

	gs := gamelogic.NewGameState(username) 

	err = pubsub.SubscribeJSON(
		conn,
		routing.ExchangePerilTopic,
		routing.ArmyMovesPrefix+"."+gs.GetUsername(),
		routing.ArmyMovesPrefix+".*",
		pubsub.Transient,
		handlerMove(gs, publishCh),
	)
	if err != nil {
		log.Fatalf("Could not subscribe to army moves: %v", err)
	}

	err = pubsub.SubscribeJSON(
		conn,
		routing.ExchangePerilTopic,
		routing.WarRecognitionsPrefix,
		routing.WarRecognitionsPrefix+".*",
		pubsub.Durable,
		handlerWar(gs, publishCh),
	)
	if err != nil {
		log.Fatalf("Could not subscribe to pause: %v", err)
	}

	err = pubsub.SubscribeJSON(
		conn,
		routing.ExchangePerilDirect,
		routing.PauseKey+"."+gs.GetUsername(),
		routing.PauseKey,
		pubsub.Transient,
		handlerPause(gs, publishCh),
	)
	if err != nil {
		log.Fatalf("Could not subscribe to pause: %v", err)
	}

	for {
		words := gamelogic.GetInput()
		if len(words) == 0 {
			continue
		}
		switch words[0] {
		case "move":
			mv, err := gs.CommandMove(words)
			if err != nil {
				fmt.Println(err)
				continue
			}

			mvKey := routing.ArmyMovesPrefix + "." + mv.Player.Username
			err = pubsub.PublishJSON(publishCh, routing.ExchangePerilTopic, mvKey, mv)
			if err != nil {
				fmt.Printf("error: %s\n", err)
				continue
			}
		case "spawn":
			err = gs.CommandSpawn(words)
			if err != nil {
				fmt.Println(err)
				continue
			}
		case "status":
			gs.CommandStatus()
		case "help":
			gamelogic.PrintClientHelp()
		case "spam":
			if len(words) < 2 {
				fmt.Println("Missing quantity of spam. Usage: spam <number of messages>")
				continue
			}

			numMessages, err := strconv.Atoi(words[1])
			if err != nil {
				fmt.Printf("error: %s\n", err)
				continue
			} 

			if numMessages < 0 {
				fmt.Println("Number of messages must be a positive integer")
				continue
			}

			for i := 0; i < numMessages; i++ {
				malLog := gamelogic.GetMaliciousLog()

				err = pubsub.PublishGob(
					publishCh,
					routing.ExchangePerilTopic,
					routing.GameLogSlug + "." + gs.Player.Username,
					routing.GameLog{
						CurrentTime: time.Now(),
						Message:     malLog,
						Username:    gs.Player.Username,
					},
				)
				if err != nil {
					fmt.Printf("error: %s\n", err)
					continue
				}
			}

		case "quit":
			gamelogic.PrintQuit()
			return
		default:
			fmt.Println("Unknown command")
		}
	}
}