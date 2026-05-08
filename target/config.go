/*
Copyright © 2022 Edgar Ramírez-Mondragón

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package target

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/viper"
)

const (
	OutputFormatJSONL   = "jsonl"
	OutputFormatJSONGZ  = "json.gz"
	OutputFormatParquet = "parquet"
)

type Config struct {
	Bucket       string `mapstructure:"bucket"`
	KeyTemplate  string `mapstructure:"key_template"`
	OutputFormat string `mapstructure:"output_format"`
}

type StreamInfo struct {
	StreamName       string
	Date             string
	TimestampSeconds int64
	Minute           int
	Hour             int
	Day              int
	Month            time.Month
	Year             int
}

func DefaultKeyTemplate(outputFormat string) string {
	switch outputFormat {
	case OutputFormatJSONGZ:
		return "{{.StreamName}}.json.gz"
	case OutputFormatParquet:
		return "{{.StreamName}}.parquet"
	default:
		return "{{.StreamName}}.jsonl"
	}
}

func normalizeOutputFormat(outputFormat string) string {
	return strings.ToLower(strings.TrimSpace(outputFormat))
}

func validateOutputFormat(outputFormat string) error {
	switch outputFormat {
	case OutputFormatJSONL, OutputFormatJSONGZ, OutputFormatParquet:
		return nil
	default:
		return fmt.Errorf("unsupported output_format %q", outputFormat)
	}
}

func ReadConfig(file string, c *Config) error {
	viper.SetConfigFile(file)

	if err := viper.ReadInConfig(); err == nil {
		log.Printf("Using config file %s", viper.ConfigFileUsed())
	} else {
		return err
	}

	if err := viper.Unmarshal(c); err != nil {
		return err
	}

	c.OutputFormat = normalizeOutputFormat(c.OutputFormat)
	if c.OutputFormat == "" {
		c.OutputFormat = OutputFormatJSONL
	}
	if err := validateOutputFormat(c.OutputFormat); err != nil {
		return err
	}

	if c.Bucket == "" {
		return errors.New("bucket is required")
	}

	if c.KeyTemplate == "" {
		c.KeyTemplate = DefaultKeyTemplate(c.OutputFormat)
	}

	return nil
}

func FillKeyTemplate(templateString string, info StreamInfo) (string, error) {
	keyTemplate := template.Must(template.New("streamKey").Parse(templateString))

	var keyBuffer bytes.Buffer
	err := keyTemplate.Execute(&keyBuffer, info)

	if err != nil {
		return "", err
	}

	return keyBuffer.String(), nil
}
