package main

import (
	"portbar/mcp"
	"portbar/ui"
)

func main() {
	mcp.StartServer()
	ui.Run()
}
