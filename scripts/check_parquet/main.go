package main

import (
	"fmt"
	"os"
	"time"

	"github.com/parquet-go/parquet-go"
)

type row struct {
	Stream        string    `parquet:"stream"`
	TimeExtracted time.Time `parquet:"time_extracted,timestamp(microsecond)"`
	Record        string    `parquet:"record"`
}

func main() {
	if len(os.Args) != 2 {
		panic("expected a parquet file path")
	}

	rows, err := parquet.ReadFile[row](os.Args[1])
	if err != nil {
		panic(err)
	}

	fmt.Println(len(rows))
	if len(rows) == 0 {
		panic("expected at least one row")
	}
}
