package main

import (
	"context"
	"log"

	"com.hiren/go_claim_submitter_agent/mcp/server/jpg-analyzer-mcp/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func MarshalJSON() ([]byte, error) {
	return nil, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "bill-image-processor", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "bill-image-processor",
		Description: "Process images from directory/folder at given location and extract bill details like bill number, bill date, and bill amount",
	}, tools.ProcessBillDirectory)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "rename-bill-file",
		Description: "Rename bill image file with bill details, for example billNumber_billAmount_billDate.jpg",
	}, tools.RenameBillFile)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}

}
