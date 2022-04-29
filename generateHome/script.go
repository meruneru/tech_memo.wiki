package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
	dirname := filepath.Dir(path)
	fmt.Println(dirname[2:])

}
