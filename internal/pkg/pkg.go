package pkg

import (
	"context"

	"github.com/Kargozaur/music_bot/internal/config"
	"github.com/Kargozaur/music_bot/internal/pkg/prep"
	"github.com/Kargozaur/music_bot/internal/pkg/routes"
	"github.com/discord-go/discord.go/bot"
)

type Pkg struct {
	Config *config.Config
	bot    *bot.Bot
	router *bot.Router
}

func New() *Pkg {
	cfg, err := config.New()
	if err != nil {
		panic(err.Error())
	}

	router := bot.NewRouter()
	b := bot.New(cfg.Token(), bot.WithRouter(router))

	routes.RegisterRoutes(router)
	prep.Prep(b)

	return &Pkg{
		Config: &cfg,
		bot:    b,
		router: router,
	}
}

func (p *Pkg) Run(ctx context.Context) error {
	if ctx == nil {
		return p.bot.Run()
	}
	return p.bot.RunContext(ctx)
}
