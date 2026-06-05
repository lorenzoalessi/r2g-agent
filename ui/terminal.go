package ui

import (
	"bufio"
	"fmt"
	"os"
	"r2go-agent/config"
	"strings"

	"r2go-agent/agent"
)

const banner = `
╔═══════════════════════════════════════════════════════╗
║       ✈️  Ready2Go Agent  —  powered by Groq           ║
║ Everything you need to know for your next trip        ║
╚═══════════════════════════════════════════════════════╝
` + "v" + config.Version + "\n"

const divider = "──────────────────────────────────────────────────────"

// Run is the main entry point for the CLI interface.
func Run(a *agent.Agent) {
	fmt.Println(banner)

	country := promptCountry()
	if country == "" {
		printError("No country provided. Exiting.")
		os.Exit(1)
	}

	fmt.Printf("\n🔍 Fetching information for: %s\n", bold(country))
	fmt.Println(divider)
	printLoading()

	result, err := a.GetInfo(country)
	if err != nil {
		printError(fmt.Sprintf("Error: %s", err.Error()))
		os.Exit(1)
	}

	printResult(result)
}

// promptCountry reads the country from args or interactively.
func promptCountry() string {
	// Allow passing country directly as a CLI argument: ./travel-law-agent "Japan"
	if len(os.Args) > 1 {
		return strings.Join(os.Args[1:], " ")
	}

	fmt.Print("🌍 Enter the country name: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

// printLoading shows a simple waiting message.
func printLoading() {
	fmt.Println("⏳ Processing request, please wait...")
	fmt.Println()
}

// printResult renders the final advice to the terminal.
func printResult(r *agent.Result) {
	fmt.Printf("📋 Legal and regulatory guide for: %s\n", bold(r.Country))
	fmt.Println(divider)
	fmt.Println()
	fmt.Println(r.Message)
	fmt.Println()
	fmt.Println(divider)
	fmt.Println("✅ End of guide. Have a safe trip and travel responsibly!")
	fmt.Println(divider)

	fmt.Print("\nPress ENTER to exit...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

// printError writes a formatted error message to stderr.
func printError(msg string) {
	fmt.Fprintf(os.Stderr, "\n ❌ %s\n", msg)
}

// bold wraps text in ANSI bold escape codes for terminals that support it.
func bold(s string) string {
	return "\033[1m" + s + "\033[0m"
}
