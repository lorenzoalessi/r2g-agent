package main

import (
	"fmt"
	"os"
	"r2go-agent/agent"
	"r2go-agent/config"
	"r2go-agent/ui"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, " ❌ Invalid configuration: %s\n", err)
		_, _ = fmt.Fprintf(os.Stderr, "   Make sure the GROQ_API_KEY environment variable is set\n")
		os.Exit(1)
	}

	travelAgent := agent.New(cfg)
	ui.Run(travelAgent)
}
