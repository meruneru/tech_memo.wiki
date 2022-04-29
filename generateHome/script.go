package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var m map[string]string

func main() {

	// 再帰あり
	filepath.Walk("../", visit)

}

func visit(path string, info os.FileInfo, err error) error {
	if strings.Contains(path, ".md") {
		printPathAndSize(path)
	}
	return nil
}

func printPathAndSize(path string) {
	dirname, filename := filepath.Split(path)
	m[dirname] = filename
	fmt.Println(dirname)
	fmt.Println(filename)

}
