package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	// Global flags
	mode        string
	internalMCP bool

	// Arguments
	scanDir    string
	libraryDir string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "mediaman <scandir> <librarydir>",
	Short: "A media management application for organizing TV shows, movies, and anime",
	Long: `MediaMan is a CLI application that helps organize and manage your media library.
It scans a source directory and organizes content into a structured library directory.

The application supports different modes for different types of media:
- tv: Television shows and series
- movies: Feature films and movies  
- anime: Japanese animation content

It can also run as an MCP (Model Context Protocol) server for integration with AI systems.`,
	Args: cobra.ExactArgs(2),
	PreRunE: func(cmd *cobra.Command, args []string) error {
		// First run the original validation
		if len(args) != 2 {
			return fmt.Errorf("requires exactly 2 arguments: <scandir> <librarydir>")
		}

		scanDir = args[0]
		libraryDir = args[1]

		// Validate mode
		validModes := map[string]bool{
			"tv":     true,
			"movies": true,
			"anime":  true,
		}

		if !validModes[mode] {
			return fmt.Errorf("invalid mode '%s'. Valid modes are: tv, movies, anime", mode)
		}

		// Validate that scan directory exists
		if _, err := os.Stat(scanDir); os.IsNotExist(err) {
			return fmt.Errorf("scan directory does not exist: %s", scanDir)
		}

		// Create library directory if it doesn't exist
		if err := os.MkdirAll(libraryDir, 0755); err != nil {
			return fmt.Errorf("failed to create library directory: %v", err)
		}

		// Convert to absolute paths
		var err error
		scanDir, err = filepath.Abs(scanDir)
		if err != nil {
			return fmt.Errorf("failed to resolve scan directory path: %v", err)
		}

		libraryDir, err = filepath.Abs(libraryDir)
		if err != nil {
			return fmt.Errorf("failed to resolve library directory path: %v", err)
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if internalMCP {
			return runMCPServer()
		}

		return runMediaManager()
	},
}

func runMCPServer() error {

	return nil
}

func runMediaManager() error {
	fmt.Println("Starting MediaMan...")
	fmt.Printf("Scan Directory: %s\n", scanDir)
	fmt.Printf("Library Directory: %s\n", libraryDir)
	fmt.Printf("Mode: %s\n", mode)

	// TODO: Implement media management functionality
	fmt.Println("Media management functionality not yet implemented")
	return nil
}

func init() {
	// Add the --mode flag
	rootCmd.Flags().StringVar(&mode, "mode", "movies", "Media type to process (tv, movies, anime)")

	// Add the --internal-run-mcp flag
	rootCmd.Flags().BoolVar(&internalMCP, "internal-run-mcp", false, "Run as MCP server for internal functionality")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
