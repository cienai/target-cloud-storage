package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		panic("expected two jsonl file paths")
	}

	verifyJSONL(os.Args[1], 4, []string{`{"id": 1}`})
	verifyJSONL(os.Args[2], 2, []string{`{"name": "A"}`})

	fmt.Println("ok")
}

func verifyJSONL(path string, expectedLines int, expectedContains []string) {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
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
