package tools

import (
	"context"
	"log"

	processor "com.hiren/go_claim_submitter_agent/mcp/server/jpg-analyzer-mcp/pkg"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FileInput struct {
	Location string `json:"Location" jsonschema:"Bill file location"`
}

func ProcessBillFile(ctx context.Context, req *mcp.CallToolRequest, input FileInput) (*mcp.CallToolResult, processor.BillDetail, error) {

	detail, err := processor.ExtractBillDetailFromImageFile(ctx, input.Location)
	if err != nil {
		log.Printf("error processing billing file %s", input.Location)
		return nil, processor.BillDetail{}, err
	}

	return nil, detail, err

}
