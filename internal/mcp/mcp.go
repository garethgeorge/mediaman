package mcp

import (
	"fmt"

	"github.com/garethgeorge/mediaman/internal/mcp/mcpthetvdb"
	"github.com/mark3labs/mcp-go/server"
)

func RunMCP() error {
	// Create a new MCP server
	s := server.NewMCPServer(
		"MediamanMCP",
		"1.0.0",
		server.WithToolCapabilities(false),
	)

	// Register the tools
	mcpthetvdb.RegisterMCP(s)

	if err := server.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}

	return nil
}
