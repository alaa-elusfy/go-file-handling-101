package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	path := "example.pdf"
	fileExists, _ := fileExists(path)
	fmt.Println("File exist: ", fileExists)

}

func fileExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) { // os.IsNotExist(err)
			return false, nil
		}
		return false, err
	}

	return true, nil
}
