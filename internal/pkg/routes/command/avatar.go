package command

import (
	"log"

	"github.com/discord-go/discord.go/bot"
	"github.com/discord-go/discord.go/users"
)

func Avatar(ctx *bot.InteractionContext) {
	avatarURL := ctx.User().AvatarURL(users.AvatarURLOptions{
		Extension: "JPG",
	})

	if avatarURL == "" {
		if err := ctx.Reply("Failed to get avatar URL"); err != nil {
			log.Println("Failed to get avatar URL")
		}
	}

	if err := ctx.Reply(avatarURL); err != nil {
		log.Println("Failed to reply with avatar url")
	}
}
