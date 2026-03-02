package cmd

import (
	"fmt"
	"os"
	"weather-cli/services"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var days int

var getCmd = &cobra.Command{
	Use:   "get [city]",
	Short: "Get the weather for a city",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		city := args[0]

		if days < 1 || days > 7 {
			color.Red("Error: --days must be between 1 and 7")
			os.Exit(1)
		}

		color.Yellow("🔍 Searching for %s...\n", city)

		location, err := services.GetCoordinates(city)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}

		weather, err := services.GetWeather(location.Latitude, location.Longitude, days)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}

		current := weather.Current
		description := services.GetWeatherDescription(current.WeatherCode)

		title := color.New(color.FgCyan, color.Bold)
		label := color.New(color.FgWhite, color.Bold)
		value := color.New(color.FgGreen)
		divider := color.New(color.FgHiBlack)

		fmt.Println()
		title.Printf("📍 %s, %s\n", location.Name, location.Country)
		divider.Println("─────────────────────────────────")
		label.Print("🌡️  Temperature:  ")
		value.Printf("%.1f°C\n", current.Temperature)
		label.Print("🌡️  Feels like:   ")
		value.Printf("%.1f°C\n", current.FeelsLike)
		label.Print("💧 Humidity:     ")
		value.Printf("%d%%\n", current.Humidity)
		label.Print("🌤️  Condition:    ")
		value.Printf("%s\n", description)

		if days > 1 {
			fmt.Println()
			title.Println("📅 Forecast:")
			divider.Println("─────────────────────────────────")

			daily := weather.Daily
			for i := 0; i < len(daily.Date); i++ {
				dayDescription := services.GetWeatherDescription(daily.WeatherCode[i])

				color.New(color.FgYellow, color.Bold).Printf("📆 %s\n", daily.Date[i])
				fmt.Printf("   %s\n", dayDescription)
				label.Print("   🌡️  Max: ")
				color.Red("%.1f°C  ", daily.MaxTemp[i])
				label.Print("Min: ")
				color.Cyan("%.1f°C\n", daily.MinTemp[i])
				label.Print("   🌧️  Rain chance: ")
				value.Printf("%.0f%%\n", daily.Humidity[i])
				fmt.Println()
			}
		}
	},
}

func init() {
	getCmd.Flags().IntVarP(&days, "days", "d", 1, "Number of forecast days (max 7)")
	rootCmd.AddCommand(getCmd)
}
