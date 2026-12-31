package routes

import (
	"log"

	"github.com/Kargozaur/music_bot/internal/pkg/routes/command"
	"github.com/discord-go/discord.go/bot"
)

func RegisterRoutes(routes *bot.Router) {
	routes.Command("ping", "Check status", command.Pong)

	validate(routes)
}

func validate(routes *bot.Router) {
	if err := routes.Validate(); err != nil {
		log.Fatal(err.Error())
	}
}
