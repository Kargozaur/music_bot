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
		log.Printf("discord.go error: %v\n", err)
	})

	b.OnDisconnect(func() {
		log.Println("disconnected")
	})
}

func RegisterRoutes(routes *bot.Router) {
	routes.Command("ping", "Check status", pong)

	validate(routes)
}

func validate(routes *bot.Router) {
	if err := routes.Validate(); err != nil {
		log.Fatal(err.Error())
	}
}
