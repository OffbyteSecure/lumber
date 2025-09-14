package main

import (
	"fmt"
	"os"

	lumber "github.com/OffbyteSecure/lumber"
	"github.com/OffbyteSecure/lumber/internal/types"
)

func main() {
	// Initialize config
	config := &types.DumperConfig{
		DbType:        "",
		ConnStr:       "",
		OutputFile:    "backup.sql",
		Compress:      false,
		BatchSize:     5000,
		MaxWorkers:    5,
		ExcludeTables: "",
	}

	// Create root command
	rootCmd := lumber.NewRootCmd(config)

	// Add version command
	rootCmd.AddCommand(lumber.NewVersionCmd())

	// Display banner
	lumber.PrintAnimatedBanner()

	// Execute command
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%s Failed to execute command: %v\n", lumber.ErrorColor("Error:"), err)
		os.Exit(1)
	}
}
