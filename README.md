# target-cloud-storage

Singer target for local storage, S3, GCS and Azure Blob Storage.

## Installation

To install this Singer target, you can download a prebuilt binary from this repository's releases page, or you can [build it from source](#build-from-source).

## Configuration

| Setting | Required | Default | Description |
|----------------|----------|-------------------------|-------------------------------|
| `bucket` | Yes | - | Blob storage [bucket URL](#bucket-urls) |
| `key_template` | No | `{{.StreamName}}.jsonl` | Template string for file keys |
| `output_format` | No | `jsonl` | Output file format: `jsonl`, `json.gz`, or `parquet` |

### Bucket URLs

| Storage | Example URL                 | Supported URL parameters                                                            |
|---------|-----------------------------|-------------------------------------------------------------------------------------|
| local   | `file:///path/to/directory` | See [supported parameters](https://pkg.go.dev/gocloud.dev/blob/fileblob#URLOpener)  |
| S3      | `s3://my-bucket`            | See [supported parameters](https://pkg.go.dev/gocloud.dev/blob/s3blob#URLOpener)    |
| Azure   | `azblob://my-container`     | See [supported parameters](https://pkg.go.dev/gocloud.dev/blob/azureblob#URLOpener) |
| GCS     | `gs://my-bucket`            | See [supported parameters](https://pkg.go.dev/gocloud.dev/blob/gcsblob#URLOpener)   |

### Available fields for `key_template`

- `StreamName`
- `Date` (YYYY-MM-DD)
- `TimestampSeconds`
- `Minute`
- `Hour`
- `Day`
- `Month`
- `Year`

Example: `{{.StreamName}}/{{.Year}}/{{.Month}}/{{.Day}}/{{.Hour}}/{{.Minute}}/{{.StreamName}}.jsonl`

## Build from source

```shell
go build -o target-cloud-storage
```

## Usage with Meltano

1. [Download the appropriate asset](#1-download-the-appropriate-asset)
1. [Add a custom Meltano plugin to your project](#2-add-a-custom-meltano-plugin-to-your-project)
1. [Run a pipeline](#3-run-a-pipeline)

### 1. Download the appropriate asset

You can see the full list of assets on this repository's releases page.

The [`gh`](https://cli.github.com/) tool makes downloading an asset easy:

```bash
gh release download v0.0.12 \
  -R "$GITHUB_REPOSITORY" \
  -p '*darwin_amd64*' \
  --clobber

tar -xvf target-cloud-storage_0.0.12_darwin_amd64.tar.gz target-cloud-storage
```

You can also install with Homebrew:

```bash
brew tap "$GITHUB_REPOSITORY" "https://github.com/$GITHUB_REPOSITORY"
brew install target-cloud-storage
```

### 2. Add a custom Meltano plugin to your project

```yaml
# meltano.yml
plugins:
  loaders:
  - name: target-cloud-storage
    namespace: target_cloud_storage
    executable: ./target-cloud-storage
    settings:
    - name: bucket
      label: Bucket
      description: Target directory (local, S3, Azure Blob)
    - name: key_template
      label: Key Template
      description: Template string for file keys
    - name: output_format
      label: Output Format
      description: Output file format: jsonl, json.gz, or parquet
    config:
      bucket: file://./output/my-bucket
      key_template: $MELTANO_EXTRACTOR_NAMESPACE/{{.StreamName}}.jsonl
      output_format: jsonl
```

For `output_format: parquet`, each row contains `stream`, `time_extracted`, and a `record` JSON string column.

You also need to ensure the local "bucket" exists:

```bash
mkdir output/my-bucket
```

### 3. Run a pipeline

```bash
meltano run tap-github target-cloud-storage
```

## Releasing

Releases are tag-based and must come from `main`.

1. Merge your change into `main`.
1. Make sure the commit you want to ship is the tip of `main` or is already contained in `main`.
1. Create an annotated tag, for example:

```bash
git tag -a v0.0.12 -m "Release v0.0.12"
git push origin v0.0.12
```

`.github/workflows/release.yml` runs on tag pushes, checks that the tagged commit is on `main`, and then runs GoReleaser to publish the GitHub release for the current repository. The release metadata is derived from the GitHub Actions repo variables, so the same workflow works for this fork without hardcoding the owner or repo name.
