package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	path := "example.txt"
	fileExists, _ := fileExists(path)
	fmt.Println("File exist: ", fileExists)

	path = "simple.txt"
	fmt.Println("File created:", createFile(path))
	fmt.Println("File created if not exist:", createFileIfNotExist(path))

	fmt.Println("Write File:", writeFile(path, []byte("Hello World")))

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

func createFile(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return nil
}

func createFileIfNotExist(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_EXCL|os.O_CREATE, 0666)
	if err != nil {
		return err
	}
	defer file.Close()
	return nil
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
