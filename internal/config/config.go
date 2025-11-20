package config

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

type Config struct {
	Domain string
}

func Load() (Config, error) {
	var cfg Config

	flag.StringVar(&cfg.Domain, "d", "", "domain to scan (e.g., example.com)")
	flag.Parse()

	return cfg, validate(&cfg)
}

func validate(cfg *Config) error {
	if cfg.Domain == "" {
		for cfg.Domain == "" {
			fmt.Print("Enter domain name: ")
			cfg.Domain = scanLine()
		}
	}

	return nil
}

func scanLine() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}
