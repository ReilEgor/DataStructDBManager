package config

import "os"

type Config struct {
	FrontendURL string
}

func LoadConfig() Config {
	return Config{
		FrontendURL: os.Getenv("FRONTEND_URL"),
	}
}
func (c *Config) IsAllFill() bool {
	return c.FrontendURL != ""
}
