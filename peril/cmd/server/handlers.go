package main

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/havokmoobii/peril/internal/gamelogic"
	"github.com/havokmoobii/peril/internal/routing"
	"github.com/havokmoobii/peril/internal/pubsub"
)

func handlerLog(publishCh *amqp.Channel) func(routing.GameLog) pubsub.AckType{
	return func(gamelog routing.GameLog) pubsub.AckType {
		defer fmt.Print("> ")
		err := gamelogic.WriteLog(gamelog)
		if err != nil {
			fmt.Println("error: Could not write log to disk.")
			return pubsub.NackRequeue
		}
		return pubsub.Ack
	}
}