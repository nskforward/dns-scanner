package main

import (
	"fmt"

	"github.com/nskforward/dns-scanner/internal/config"
)

const VERSION = "0.0.1-dev"

func main() {
	fmt.Println("Welcome to DNS scanner utility", VERSION)
	err := run()
	if err != nil {
		fmt.Println("fatal:", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	fmt.Println("info: domain to scan:", cfg.Domain)

	return nil
}
