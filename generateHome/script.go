package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {

	// 再帰あり
	filepath.Walk(os.Args[1], visit)

}

func visit(path string, info os.FileInfo, err error) error {
	if strings.Contains(path, ".md") {
		printPathAndSize(path)
	}
	return nil
}

func printPathAndSize(path string) {
	_, filename := filepath.Split(path)
	fmt.Println("- [" + filename + "](" + path + ")")

}
