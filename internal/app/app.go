package app

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/Kargozaur/music_bot/internal/pkg"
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

	if err := a.pkg.Run(sigCtx); err != nil {
		log.Fatal(err.Error())
	}
}
