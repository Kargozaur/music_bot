package routes

import (
	"log"

	"github.com/discord-go/discord.go/bot"
)

func Prep(b *bot.Bot) {
	b.OnReady(func(ctx *bot.ReadyContext) {
		log.Printf("Bot ready with user name %s and user id %s\n", ctx.User.Username, ctx.User.ID.String())
	})

	b.OnError(func(err error) {
		log.Printf("discord.go error: %v", err)
	})
}

func RegisterRoutes(routes *bot.Router) {
	routes.Command("ping", "Check status", pong)
}
