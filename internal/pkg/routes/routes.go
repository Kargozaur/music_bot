package routes

import (
	"log"

	"github.com/Kargozaur/music_bot/internal/pkg/routes/command"
	"github.com/discord-go/discord.go/bot"
	"github.com/discord-go/discord.go/interactions"
)

func RegisterRoutes(routes *bot.Router) {
	routes.Command("ping", "Check status", command.Pong)
	routes.Command("getav", "Get your avatar URL", command.Avatar)

	withInteractions(routes)
	validate(routes)
}

func withInteractions(routes *bot.Router) {
	routes.Command("greet", "Greet a person", command.Greet,
		interactions.ApplicationCommandOption{
			Type: interactions.ApplicationCommandOptionTypeBoolean, Name: "shout", Description: "greet with a shout",
		})
}

func validate(routes *bot.Router) {
	if err := routes.Validate(); err != nil {
		log.Fatal(err.Error())
	}
}
