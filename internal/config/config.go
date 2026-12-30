package config

import "github.com/Kargozaur/music_bot/internal/util/envreader"

type Config struct {
	addr  string
	token string
}

func New() (Config, error) {
	token := envreader.Read("bot_token", "")
	if token == "" {
		return Config{}, ErrNoToken
	}

	addr := envreader.Read("addr", ":8080")

	return Config{
		addr:  addr,
		token: token,
	}, nil
}

func (c *Config) Token() string {
	return c.token
}

func (c *Config) Addr() string {
	return c.addr
}
