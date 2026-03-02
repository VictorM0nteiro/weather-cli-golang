package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "weather",
	Short: "A CLI tool to fetch weather information",
	Long:  "Weather CLI is a tool to check current weather and forecasts for any city in the world.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
