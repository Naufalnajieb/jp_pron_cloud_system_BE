package storage

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// NewAudioStorageFromEnv memilih implementasi storage berdasarkan environment.
func NewAudioStorageFromEnv(ctx context.Context) (AudioStorage, error) {
	driver := strings.ToLower(strings.TrimSpace(
		os.Getenv("AUDIO_STORAGE_DRIVER"),
	))

	if driver == "" {
		driver = "local"
	}

	switch driver {
	case "local":
		localDir := strings.TrimSpace(
			os.Getenv("AUDIO_STORAGE_LOCAL_DIR"),
		)

		if localDir == "" {
			localDir = "var"
		}

		// Membuat local storage untuk development.
		return NewLocalAudioStorage(localDir)

	case "s3":
		bucket := strings.TrimSpace(
			os.Getenv("AUDIO_STORAGE_S3_BUCKET"),
		)

		region := strings.TrimSpace(
			os.Getenv("AWS_REGION"),
		)

		prefix := strings.TrimSpace(
			os.Getenv("AUDIO_STORAGE_S3_PREFIX"),
		)

		// Membuat S3 storage untuk deployment AWS.
		return NewS3AudioStorage(
			ctx,
			bucket,
			region,
			prefix,
		)

	default:
		return nil, fmt.Errorf(
			"unsupported AUDIO_STORAGE_DRIVER: %s",
			driver,
		)
	}
}
