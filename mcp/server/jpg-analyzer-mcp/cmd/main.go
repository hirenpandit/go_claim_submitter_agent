package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"

	billing "com.hiren/go_cli_demo/mcp/server/jpg-analyzer-mcp/openai"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Input struct {
	Location string `json:"location" jsonschema:"location of file"`
}

type BillOutput struct {
	BillNum    string `json:"billNum" jsonschema:"Bill number"`
	BillDate   string `json:"billDate" jsonschema:"Bill date"`
	BillAmount string `json:"billAmount" jsonschema:"Bill amount"`
	FileName   string `json:"fileName" jsonschema:"File Name"`
}

func MarshalJSON() ([]byte, error) {
	return nil, nil
}

type RenameOutput struct {
	Status string `json:"status" jsonschema:"Status"`
}

func RenameFile(ctx context.Context, req *mcp.CallToolRequest, billDetail BillOutput) (*mcp.CallToolResult, RenameOutput, error) {

	idx := strings.LastIndexAny(billDetail.FileName, "/")
	var path string
	if idx == -1 {
		return nil, RenameOutput{"Failed"}, errors.New("faield to rename")
	}
	path = billDetail.FileName[:idx]
	os.Rename(billDetail.FileName, path+"/"+billDetail.BillNum+"_"+billDetail.BillAmount+"_"+billDetail.BillDate+".jpg")
	return nil, RenameOutput{"Ok"}, nil
}

func AnalyzeJpg(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	BillOutput,
	error,
) {

	log.Println(">>>>>>>>>>>> getting bill details from image at ", input.Location)

	bill, err := billing.GetBillDetails(ctx, input.Location)

	output := BillOutput{
		BillNum:    bill.BillNumber,
		BillAmount: bill.BillAmount,
		BillDate:   bill.BillDate,
		FileName:   input.Location,
	}
	return nil, output, err
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "jpg-analyzer", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "extract-bill-details",
		Description: "Analyze bill photo and extract bill details",
	}, AnalyzeJpg)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "rename-file",
		Description: "Rename file with bill details",
	}, RenameFile)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}

}
