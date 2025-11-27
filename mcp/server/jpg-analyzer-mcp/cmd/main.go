package main

import (
	"context"
	"log"
	"os"
	"path"
	"path/filepath"

	"com.hiren/go_claim_submitter_agent/mcp/server/jpg-analyzer-mcp/tools"
	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func MarshalJSON() ([]byte, error) {
	return nil, nil
}

func main() {

	//load env variables
	ex, err := os.Executable()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	exPath := filepath.Dir(ex)
	envPath := path.Join(exPath, ".env")
	err = godotenv.Load(envPath)
	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "bill-image-processor", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "bill-image-bulk-processor",
		Description: "Process images from directory/folder at given location and extract bill details like bill number, bill date, and bill amount",
	}, tools.ProcessBillDirectory)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "bill-image-processor",
		Description: "Process bill image and from given location and extract bill details like bill number, bill date and bill amount",
	}, tools.ProcessBillFile)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "rename-bill-file",
		Description: "Rename bill image file with bill details, for example billNumber_billAmount_billDate.jpg",
	}, tools.RenameBillFile)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}

}
