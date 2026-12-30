package routes

import (
	"log"

	"github.com/discord-go/discord.go/bot"
)

func pong(ctx *bot.InteractionContext) {
	if err := ctx.Reply("pong"); err != nil {
		log.Printf("failed to respond to a message: %v", err)
	}
}
