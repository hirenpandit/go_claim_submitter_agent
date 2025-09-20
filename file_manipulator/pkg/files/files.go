package files

import (
	"errors"
	"os"
	"strconv"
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

func RenameFilesTo(dir string, to string) ([]string, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string = []string{}
	for i, file := range items {
		if strings.HasPrefix(file.Name(), ".") {
			continue
		}
		if file.IsDir() {
			continue
		}
		extIndex := strings.LastIndex(file.Name(), ".")
		var ext string = ""
		if extIndex != -1 {
			ext = file.Name()[extIndex:]
		}
		err = os.Rename(dir+"/"+file.Name(), dir+"/"+to+strconv.Itoa(i-1)+ext)
		if err != nil {
			return nil, err
		}
		files = append(files, to+strconv.Itoa(i-1)+ext)
	}
	return files, nil
}
