package processor

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
)

type BillDetail struct {
	BillNumber       string `json:"bill_number"`
	BillAmount       string `json:"bill_amount"`
	BillDate         string `json:"bill_date"`
	OriginalFileName string `json:"original_file_name"`
}

func ProcessBillDirectory(ctx context.Context, dirPath string) ([]BillDetail, error) {

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatalf("Invalid dir path %v", err)
	}

	details := []BillDetail{}

	for _, entry := range entries {

		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()

		if err != nil {
			log.Fatalf("errro getting info %v", err)
		}
		billPath := path.Join(dirPath, info.Name())
		log.Println(">>> Bill image full path: ", billPath)
		detail, err := ExtractBillDetailFromImageFile(ctx, billPath)

		if err != nil {
			log.Fatalf("error extracting bill details %v", err)
		}
		detail.OriginalFileName = path.Join(dirPath, entry.Name())
		details = append(details, detail)

	}

	return details, nil

}

func ExtractBillDetailFromImageFile(ctx context.Context, imagePath string) (BillDetail, error) {

	apiKey := os.Getenv("OPEN_AI_API_KEY")
	client := openai.NewClient(option.WithAPIKey(apiKey))
	// client := openai.NewClient(option.WithAPIKey(""))

	imageToBase64, err := encodeImageToBase64(imagePath)

	if err != nil {
		log.Printf("%v", err)
		return BillDetail{}, err
	}

	// Request: describe the image
	resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModelGPT4_1, // or gpt-4o-mini
		Messages: []openai.ChatCompletionMessageParamUnion{
			{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfArrayOfContentParts: []openai.ChatCompletionContentPartUnionParam{
							openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{
								URL: "data:image/jpeg;base64," + imageToBase64,
							}),
						},
					},
				},
			},
			{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(`Extract only the bill number, bill amount and bill date from this image. Reply strictly in JSON:{ "bill_number": "<number>", "bill_amount": "<amount>", "bill_date": "<date>" }`),
					},
				},
			},
		},
	})

	if err != nil {
		return BillDetail{}, fmt.Errorf("failed to generate completion from OpenAI: %w", err)
	}

	// Extract and return the bill number from the response.
	if len(resp.Choices) > 0 {
		raw := resp.Choices[0].Message.JSON.Content.Raw()

		re := regexp.MustCompile("(?s)```(?:json)?\\s*(.*?)\\s*```")
		matches := re.FindStringSubmatch(raw)

		jsonStr := raw
		if len(matches) > 1 {
			jsonStr = matches[1]
		}

		// Clean extra whitespace
		clean := strings.TrimSpace(jsonStr)
		clean = strings.ReplaceAll(clean, "\n", "")
		// log.Println("clean: ", clean)
		unquote, err := strconv.Unquote(`"` + clean + `"`)
		if err != nil {
			log.Println("unquote err >>", err)
			return BillDetail{}, err
		}
		// log.Println("unquote: ", unquote)
		var billDetail BillDetail
		err = json.Unmarshal([]byte(unquote), &billDetail)
		if err != nil {
			log.Println("unmarshal err >>", err)
			return BillDetail{}, err
		}

		return billDetail, nil
	}

	return BillDetail{}, fmt.Errorf("OpenAI response was empty")

}

func encodeImageToBase64(filepath string) (string, error) {
	fileData, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(fileData), nil
}
