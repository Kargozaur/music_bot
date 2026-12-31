package command

import (
	"log"

	"github.com/discord-go/discord.go/bot"
)

func Pong(ctx *bot.InteractionContext) {
	if err := ctx.Reply("pong"); err != nil {
		log.Printf("failed to respond to a message: %v", err)
	}
}
