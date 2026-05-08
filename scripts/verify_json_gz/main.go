package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		panic("expected two json.gz file paths")
	}

	verifyJSONGZ(os.Args[1], 4, []string{`{"id": 1}`})
	verifyJSONGZ(os.Args[2], 2, []string{`{"name": "A"}`})

	fmt.Println("ok")
}

func verifyJSONGZ(path string, expectedLines int, expectedContains []string) {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader, err := gzip.NewReader(file)
	if err != nil {
		panic(err)
	}
	defer reader.Close()

	scanner := bufio.NewScanner(reader)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	if len(lines) != expectedLines {
		panic(fmt.Sprintf("expected %d lines in %s, got %d", expectedLines, path, len(lines)))
	}

	for _, expected := range expectedContains {
		found := false
		for _, line := range lines {
			if line == expected {
				found = true
				break
			}
		}
		if !found {
			panic(fmt.Sprintf("expected to find %q in %s", expected, path))
		}
	}
}
