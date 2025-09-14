package lumber

import (
	"fmt"
	"strings"
	"time"

	"github.com/OffbyteSecure/dump_util/pkg/dump_util"
	"github.com/OffbyteSecure/dump_util/pkg/dump_util/types"
	dt "github.com/OffbyteSecure/lumber/internal/types"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// Colors for output
var (
	InfoColor    = color.New(color.FgCyan).SprintFunc()
	SuccessColor = color.New(color.FgGreen).SprintFunc()
	ErrorColor   = color.New(color.FgRed).SprintFunc()
	WarnColor    = color.New(color.FgYellow).SprintFunc()
	BannerColor  = color.New(color.FgMagenta, color.Bold).SprintFunc()
)

// ASCII art for "Lumber"
var banner = []string{
	"         ____                        ",
	"        |  __|                       ",
	"        | |__ _   _ _ __   ___ _ __  ",
	"        |  __| | | | '_ \\ / __| '_ \\ ",
	"        | |  | |_| | |_) | (__| |_) |",
	"        |_|   \\__,_|_.__/ \\___|_.__/ ",
	"                                     ",
}

// Version information
const (
	Version = "v0.1.1"
	Author  = "OffbyteSecure"
	Website = "https://offbytesecure.com"
)

// PrintAnimatedBanner displays the ASCII art with a line-by-line animation.
func PrintAnimatedBanner() {
	fmt.Println()
	for _, line := range banner {
		fmt.Printf("%s%s\n", BannerColor(line), strings.Repeat(" ", 10))
		time.Sleep(100 * time.Millisecond) // Delay for animation effect
	}
	fmt.Printf("%sAuthor: %s\n", InfoColor("Info: "), Author)
	fmt.Printf("%sWebsite: %s\n", InfoColor("Info: "), Website)
	fmt.Printf("%sVersion: %s\n", InfoColor("Info: "), Version)
	fmt.Println()
}

// NewRootCmd creates a new Cobra root command for the dumper CLI.
func NewRootCmd(config *dt.DumperConfig) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "lumber",
		Short: "A CLI tool for database backups",
		Long: `lumber is a command-line tool to create database backups for PostgreSQL, MySQL, or MongoDB.
It supports compression, batch processing, and table exclusion for efficient backups.
Author: ` + Author + `
Website: ` + Website,
		Run: func(cmd *cobra.Command, args []string) {
			// Validate inputs
			if err := validateInputs(config); err != nil {
				fmt.Printf("%s %s\n", ErrorColor("Error:"), err)
				return
			}

			fmt.Printf("%s Starting database dump for %s...\n", InfoColor("Info:"), config.DbType)
			opts := &types.BackupOptions{
				Compress:   config.Compress,
				BatchSize:  config.BatchSize,
				MaxWorkers: config.MaxWorkers,
				Exclude:    filterExcludeTables(config.ExcludeTables),
			}

			if err := dump_util.DumpDatabase(config.DbType, config.ConnStr, config.OutputFile, opts); err != nil {
				fmt.Printf("%s Failed to dump database: %v\n", ErrorColor("Error:"), err)
				return
			}
			fmt.Printf("%s Dump completed successfully: %s\n", SuccessColor("Success:"), config.OutputFile)
		},
	}

	// Define flags
	rootCmd.Flags().StringVarP(&config.DbType, "type", "t", "", "Database type (required: postgres, mysql, mongodb)")
	rootCmd.Flags().StringVarP(&config.ConnStr, "conn", "c", "", "Database connection string (required)")
	rootCmd.Flags().StringVarP(&config.OutputFile, "output", "o", "backup.sql", "Output file path for the dump (default: backup.sql)")
	rootCmd.Flags().BoolVarP(&config.Compress, "compress", "z", false, "Enable gzip compression for the output file")
	rootCmd.Flags().IntVarP(&config.BatchSize, "batch-size", "b", 5000, "Number of rows to process per batch (min: 1)")
	rootCmd.Flags().IntVarP(&config.MaxWorkers, "workers", "w", 5, "Maximum number of concurrent workers (min: 1, max: 50)")
	rootCmd.Flags().StringVar(&config.ExcludeTables, "exclude", "", "Comma-separated list of tables/collections to exclude")

	// Mark required flags
	rootCmd.MarkFlagRequired("type")
	rootCmd.MarkFlagRequired("conn")

	return rootCmd
}

// NewVersionCmd creates a new Cobra command for displaying version information.
func NewVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of dumper",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%s dumper version %s\n", InfoColor("Version:"), Version)
			fmt.Printf("%s Author: %s\n", InfoColor("Author:"), Author)
			fmt.Printf("%s Website: %s\n", InfoColor("Website:"), Website)
		},
	}
}

// validateInputs checks flag values for correctness.
func validateInputs(config *dt.DumperConfig) error {
	// Validate dbType
	validTypes := map[string]bool{"postgres": true, "mysql": true, "mongodb": true}
	if !validTypes[strings.ToLower(config.DbType)] {
		return fmt.Errorf("invalid database type: %s (must be postgres, mysql, or mongodb)", config.DbType)
	}

	// Validate batchSize
	if config.BatchSize < 1 {
		return fmt.Errorf("batch-size must be at least 1, got %d", config.BatchSize)
	}

	// Validate maxWorkers
	if config.MaxWorkers < 1 || config.MaxWorkers > 50 {
		return fmt.Errorf("workers must be between 1 and 50, got %d", config.MaxWorkers)
	}

	// Validate output file
	if config.OutputFile == "" {
		return fmt.Errorf("output file path cannot be empty")
	}

	return nil
}

// filterExcludeTables processes the excludeTables string, removing empty entries.
func filterExcludeTables(exclude string) []string {
	if exclude == "" {
		return nil
	}
	var result []string
	for _, table := range strings.Split(exclude, ",") {
		if trimmed := strings.TrimSpace(table); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
