package tools

import (
	"context"
	"os"
	"path"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type RenameOutput struct {
	Status string `json:"status" jsonschema:"Status"`
}

func RenameBillFile(ctx context.Context, req *mcp.CallToolRequest, billDetails Output) (*mcp.CallToolResult, RenameOutput, error) {

	for _, billDetail := range billDetails.Details {
		newFileName := path.Join(billDetails.Dir, billDetail.BillNum+"_"+billDetail.BillAmount+"_"+billDetail.BillDate+".jpg")
		err := os.Rename(billDetail.FileName, newFileName)
		if err != nil {
			return nil, RenameOutput{}, err
		}
	}

	return nil, RenameOutput{"Ok"}, nil
}
