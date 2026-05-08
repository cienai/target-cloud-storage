package target

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gocloud.dev/blob"

	"github.com/parquet-go/parquet-go"
)

type streamWriter interface {
	WriteRecord(RecordMessage) error
	Close() error
}

type jsonlStreamWriter struct {
	writer *blob.Writer
}

func (w *jsonlStreamWriter) WriteRecord(message RecordMessage) error {
	_, err := fmt.Fprintln(w.writer, string(message.Record))
	return err
}

func (w *jsonlStreamWriter) Close() error {
	return w.writer.Close()
}

type jsonGZStreamWriter struct {
	writer *blob.Writer
	gz     *gzip.Writer
}

func (w *jsonGZStreamWriter) WriteRecord(message RecordMessage) error {
	_, err := fmt.Fprintln(w.gz, string(message.Record))
	return err
}

func (w *jsonGZStreamWriter) Close() error {
	gzErr := w.gz.Close()
	writerErr := w.writer.Close()
	if gzErr != nil {
		return gzErr
	}
	return writerErr
}

type parquetRecord struct {
	Stream        string    `parquet:"stream"`
	TimeExtracted time.Time `parquet:"time_extracted,timestamp(microsecond)"`
	Record        string    `parquet:"record"`
}

type parquetStreamWriter struct {
	writer      *blob.Writer
	parquetFile *parquet.GenericWriter[parquetRecord]
}

func (w *parquetStreamWriter) WriteRecord(message RecordMessage) error {
	if !json.Valid(message.Record) {
		return fmt.Errorf("invalid JSON record for stream %q", message.Stream)
	}

	_, err := w.parquetFile.Write([]parquetRecord{{
		Stream:        message.Stream,
		TimeExtracted: message.TimeExtracted,
		Record:        string(message.Record),
	}})
	return err
}

func (w *parquetStreamWriter) Close() error {
	parquetErr := w.parquetFile.Close()
	writerErr := w.writer.Close()
	if parquetErr != nil {
		return parquetErr
	}
	return writerErr
}

func newStreamWriter(ctx context.Context, bucket *blob.Bucket, objectKey string, outputFormat string) (streamWriter, error) {
	writer, err := bucket.NewWriter(ctx, objectKey, nil)
	if err != nil {
		return nil, err
	}

	switch outputFormat {
	case OutputFormatJSONL:
		return &jsonlStreamWriter{writer: writer}, nil
	case OutputFormatJSONGZ:
		return &jsonGZStreamWriter{writer: writer, gz: gzip.NewWriter(writer)}, nil
	case OutputFormatParquet:
		return &parquetStreamWriter{
			writer:      writer,
			parquetFile: parquet.NewGenericWriter[parquetRecord](writer),
		}, nil
	default:
		_ = writer.Close()
		return nil, fmt.Errorf("unsupported output_format %q", outputFormat)
	}
}
