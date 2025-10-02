package main

import "github.com/garethgeorge/mediaman/internal/mcp"

func main() {
	mcp.RunMCP()
	// ctx := context.Background()

	// // Create MCPHost instance with default configuration
	// host, err := sdk.New(ctx, &sdk.Options{
	// 	Model:        "ollama:gpt-oss:20b",
	// 	SystemPrompt: "You are a helpful assistant.",
	// 	MaxSteps:     10,
	// 	Streaming:    false,
	// 	Quiet:        false,
	// })
	// if err != nil {
	// 	panic(err)
	// }
	// defer host.Close()

	// // Send a prompt and get response
	// fmt.Println("Sending prompt...")
	// response, err := host.Prompt(ctx, "What is 2+2?")
	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(response)
}
