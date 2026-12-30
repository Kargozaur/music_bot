package pkg

import (
	"github.com/Kargozaur/music_bot/internal/config"
	"github.com/discord-go/discord.go/bot"
)

type Pkg struct {
	Config *config.Config
	Bot    *bot.Bot
	Router *bot.Router
}

func New() *Pkg {
	cfg, err := config.New()
	if err != nil {
		panic(err.Error())
	}

	router := bot.NewRouter()
	b := bot.New(cfg.Token(), bot.WithRouter(router))

	return &Pkg{
		Config: &cfg,
		Bot:    b,
		Router: router,
	}
}
