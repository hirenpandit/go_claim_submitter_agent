package tools

import (
	"context"
	"log"

	processor "com.hiren/go_claim_submitter_agent/mcp/server/jpg-analyzer-mcp/pkg"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Input struct {
	Location string `json:"location" jsonschema:"location of file"`
}

type Output struct {
	Details []Detail `json:"billDetails" jsonschema:"Bill Details"`
	Dir     string   `json:"dir" jsonschema:"Directory Location"`
}

type Detail struct {
	BillNum    string `json:"billNum" jsonschema:"Bill number"`
	BillDate   string `json:"billDate" jsonschema:"Bill date"`
	BillAmount string `json:"billAmount" jsonschema:"Bill amount"`
	FileName   string `json:"fileName" jsonschema:"File Name"`
}

func ProcessBillDirectory(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {

	billDetails, err := processor.ProcessBillDirectory(ctx, input.Location)

	if err != nil {
		log.Printf("error processing bulk bill images %v\n", err)
		return nil, Output{}, err
	}

	output := []Detail{}
	for _, bill := range billDetails {
		op := Detail{
			BillNum:    bill.BillNumber,
			BillAmount: bill.BillAmount,
			BillDate:   bill.BillDate,
			FileName:   bill.OriginalFileName,
		}
		output = append(output, op)
	}

	return nil, Output{Details: output, Dir: input.Location}, err
}
