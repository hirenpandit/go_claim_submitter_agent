package files

import (
	"errors"
	"os"
	"strings"
)

func ExtractFiles(dir string) ([]string, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.New("invalid directory")
	}
	var files []string = []string{}
	for _, file := range items {
		if strings.HasPrefix(file.Name(), ".") {
			continue
		}
		files = append(files, file.Name())
	}
	return files, nil
}
