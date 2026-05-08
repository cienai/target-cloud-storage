package target

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gocloud.dev/blob"

	_ "gocloud.dev/blob/fileblob"

	"github.com/parquet-go/parquet-go"
)

func TestJSONLWriter(t *testing.T) {
	bucket, dir := openFileBucket(t)
	defer bucket.Close()

	writer, err := newStreamWriter(context.Background(), bucket, "test.jsonl", OutputFormatJSONL)
	if err != nil {
		t.Fatal(err)
	}

	message := RecordMessage{
		Message:       Message{Type: "RECORD"},
		Stream:        "test",
		Record:        json.RawMessage(`{"id":3}`),
		TimeExtracted: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	}

	if err := writer.WriteRecord(message); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "test.jsonl"))
	if err != nil {
		t.Fatal(err)
	}

	if got, want := string(data), "{\"id\":3}\n"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestJSONGZWriter(t *testing.T) {
	bucket, dir := openFileBucket(t)
	defer bucket.Close()

	writer, err := newStreamWriter(context.Background(), bucket, "test.json.gz", OutputFormatJSONGZ)
	if err != nil {
		t.Fatal(err)
	}

	message := RecordMessage{
		Message:       Message{Type: "RECORD"},
		Stream:        "test",
		Record:        json.RawMessage(`{"id":3}`),
		TimeExtracted: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	}

	if err := writer.WriteRecord(message); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "test.json.gz"))
	if err != nil {
		t.Fatal(err)
	}

	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := string(decompressed), "{\"id\":3}\n"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestParquetWriter(t *testing.T) {
	bucket, dir := openFileBucket(t)
	defer bucket.Close()

	writer, err := newStreamWriter(context.Background(), bucket, "test.parquet", OutputFormatParquet)
	if err != nil {
		t.Fatal(err)
	}

	message := RecordMessage{
		Message:       Message{Type: "RECORD"},
		Stream:        "test",
		Record:        json.RawMessage(`{"id":3,"name":"test"}`),
		TimeExtracted: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
	}

	if err := writer.WriteRecord(message); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	rows, err := parquet.ReadFile[parquetRecord](filepath.Join(dir, "test.parquet"))
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}

	if rows[0].Stream != "test" {
		t.Fatalf("expected stream %q, got %q", "test", rows[0].Stream)
	}

	if !rows[0].TimeExtracted.Equal(message.TimeExtracted) {
		t.Fatalf("expected time %s, got %s", message.TimeExtracted, rows[0].TimeExtracted)
	}

	if rows[0].Record != `{"id":3,"name":"test"}` {
		t.Fatalf("expected record %q, got %q", `{"id":3,"name":"test"}`, rows[0].Record)
	}
}

func openFileBucket(t *testing.T) (*blob.Bucket, string) {
	t.Helper()

	dir := t.TempDir()
	bucket, err := blob.OpenBucket(context.Background(), "file://"+dir)
	if err != nil {
		t.Fatal(err)
	}

	return bucket, dir
}
