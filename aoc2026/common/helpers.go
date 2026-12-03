package common

import (
	"bufio"
	"log"
	"os"
)

func FileScannerByLine(filename string) *bufio.Scanner {
	// read the file
	f, err := os.Open(filename)
	if err != nil {
		f.Close()
		log.Fatal(err)
		return nil
	}
	return bufio.NewScanner(f)
}
