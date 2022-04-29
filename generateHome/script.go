package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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
	// ファイルサイズの取得
	var s syscall.Stat_t
	syscall.Stat(path, &s)

	fmt.Print(path)
	fmt.Print(": ")
	fmt.Print(s.Size)
	fmt.Println(" bytes")

}
