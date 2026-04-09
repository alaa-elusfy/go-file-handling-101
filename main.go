package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"
)

func main() {
	path := "example.txt"
	fileExists, _ := fileExists(path)
	fmt.Println("File exist: ", fileExists)

	path = "simple.txt"
	fmt.Println("File created:", createFile(path))
	fmt.Println("File created if not exist:", createFileIfNotExist(path))

	fmt.Println("Write File:", writeFile(path, []byte("Hello World")))
	fmt.Println("Append File:", appendFile(path, []byte("\nGood Bye")))

	data, _ := readFile(path)
	fmt.Println("File Content:\n-------------\n" + string(data))
	fmt.Println("-------------")

	pathDummyFile := "dummy.txt"
	fmt.Println("Delete File:", deleteFile(pathDummyFile))

	size, modTime, _ := fileStats(path)
	fmt.Println("File Size:", size)
	fmt.Println("File Last Modified Time:", modTime)

	copiedPath := "copy.txt"
	fmt.Println("Copying File:", copyFile(path, copiedPath))

	fmt.Println("\nListed Files:")
	listedFiles, _ := listDirFiles("./")
	for _, file := range listedFiles {
		fmt.Println(file.Name())
	}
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

func appendFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(data)
	return err
}

func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func deleteFile(path string) error {
	return os.Remove(path)
}

func fileStats(path string) (int64, time.Time, error) {
	file, err := os.Lstat(path)
	if err != nil {
		return -1, time.Time{}, err
	}

	size := file.Size()
	modTime := file.ModTime()

	return size, modTime, nil
}

func copyFile(srcPath, destPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dest, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer dest.Close()

	_, err = io.Copy(dest, src)
	if err != nil {
		return err
	}

	return dest.Sync()
}

func listDirFiles(dirPath string) ([]fs.DirEntry, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	listedFiles := make([]fs.DirEntry, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			listedFiles = append(listedFiles, entry)
		}
	}
	return listedFiles, nil
}
