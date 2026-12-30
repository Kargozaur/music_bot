package app

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/Kargozaur/music_bot/internal/pkg"
	"github.com/Kargozaur/music_bot/internal/routes"
)

type App struct {
	pkg *pkg.Pkg
}

func New() *App {
	pkg := pkg.New()
	return &App{
		pkg: pkg,
	}
}

func (a *App) Run() {
	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGKILL, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	routes.Prep(a.pkg.Bot)
	routes.RegisterRoutes(a.pkg.Router)

	if err := a.pkg.Bot.RunContext(sigCtx); err != nil {
		log.Fatal(err.Error())
	}
}
