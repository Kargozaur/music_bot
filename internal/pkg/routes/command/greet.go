package command

import (
	"fmt"
	"log"
	"strings"

	"github.com/discord-go/discord.go/bot"
)

func Greet(ctx *bot.InteractionContext) {
	name := ctx.User().Username
	if strings.TrimSpace(name) == "" {
		name = "friend"
	}

	message := fmt.Sprintf("Hello, %s", name)
	if ctx.OptionBool("shout") {
		message = strings.ToUpper(message)
	}

	if err := ctx.Reply(message); err != nil {
		log.Printf("Failed to reply: %v", err)
	}
}
