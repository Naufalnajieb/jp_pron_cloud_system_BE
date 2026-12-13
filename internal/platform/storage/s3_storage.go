package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"strings"

	aws "github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// s3Client mendefinisikan operasi S3 yang digunakan aplikasi.
type s3Client interface {
	PutObject(
		ctx context.Context,
		input *s3.PutObjectInput,
		options ...func(*s3.Options),
	) (*s3.PutObjectOutput, error)

	GetObject(
		ctx context.Context,
		input *s3.GetObjectInput,
		options ...func(*s3.Options),
	) (*s3.GetObjectOutput, error)

	DeleteObject(
		ctx context.Context,
		input *s3.DeleteObjectInput,
		options ...func(*s3.Options),
	) (*s3.DeleteObjectOutput, error)
}

// S3AudioStorage mengimplementasikan penyimpanan audio menggunakan Amazon S3.
type S3AudioStorage struct {
	client s3Client
	bucket string
	prefix string
}

// NewS3AudioStorage membuat storage audio yang menggunakan Amazon S3.
func NewS3AudioStorage(
	ctx context.Context,
	bucket string,
	region string,
	prefix string,
) (*S3AudioStorage, error) {
	bucket = strings.TrimSpace(bucket)
	region = strings.TrimSpace(region)
	prefix = strings.Trim(strings.TrimSpace(prefix), "/")

	if bucket == "" {
		return nil, fmt.Errorf("S3 bucket name is required")
	}

	if region == "" {
		return nil, fmt.Errorf("AWS region is required")
	}

	if prefix != "" {
		cleanPrefix := path.Clean(prefix)

		if cleanPrefix != prefix ||
			cleanPrefix == "." ||
			strings.HasPrefix(cleanPrefix, "../") {
			return nil, ErrInvalidAudioKey
		}
	}

	// Memuat konfigurasi dan kredensial AWS dari default credential chain.
	awsConfig, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(region),
	)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	return &S3AudioStorage{
		client: s3.NewFromConfig(awsConfig),
		bucket: bucket,
		prefix: prefix,
	}, nil
}

// getS3ContentType menentukan MIME type berdasarkan ekstensi audio.
func getS3ContentType(extension string) (string, error) {
	switch strings.ToLower(extension) {
	case ".ogg":
		return "audio/ogg", nil
	case ".webm":
		return "audio/webm", nil
	case ".wav":
		return "audio/wav", nil
	case ".mp3":
		return "audio/mpeg", nil
	case ".m4a":
		return "audio/mp4", nil
	default:
		return "", ErrInvalidExtension
	}
}

// generateS3Key membuat object key dengan prefix bucket.
func (s *S3AudioStorage) generateS3Key(extension string) (string, error) {
	objectKey, err := generateObjectKey(extension)
	if err != nil {
		return "", err
	}

	if s.prefix != "" {
		objectKey = path.Join(s.prefix, objectKey)
	}

	return objectKey, nil
}

// validateS3Key memastikan object key berada dalam direktori audio yang diizinkan.
func (s *S3AudioStorage) validateS3Key(key string) (string, error) {
	key = strings.TrimSpace(key)

	if key == "" ||
		strings.HasPrefix(key, "/") ||
		strings.Contains(key, "\\") {
		return "", ErrInvalidAudioKey
	}

	cleanKey := path.Clean(key)

	if cleanKey != key ||
		cleanKey == "." ||
		cleanKey == ".." ||
		strings.HasPrefix(cleanKey, "../") {
		return "", ErrInvalidAudioKey
	}

	relativeKey := cleanKey

	if s.prefix != "" {
		expectedPrefix := s.prefix + "/"

		if !strings.HasPrefix(cleanKey, expectedPrefix) {
			return "", ErrInvalidAudioKey
		}

		relativeKey = strings.TrimPrefix(cleanKey, expectedPrefix)
	}

	if !strings.HasPrefix(relativeKey, "audio/") {
		return "", ErrInvalidAudioKey
	}

	return cleanKey, nil
}

// Save menyimpan audio ke S3 dan mengembalikan object key.
func (s *S3AudioStorage) Save(
	ctx context.Context,
	source io.Reader,
	extension string,
) (string, error) {
	if source == nil {
		return "", fmt.Errorf("audio source is required")
	}

	extension, err := validateExtension(extension)
	if err != nil {
		return "", err
	}

	contentType, err := getS3ContentType(extension)
	if err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	// Membaca audio dengan batas ukuran maksimal.
	audioData, err := io.ReadAll(
		io.LimitReader(
			&contextReader{
				ctx:    ctx,
				source: source,
			},
			MaxAudioSize+1,
		),
	)
	if err != nil {
		return "", fmt.Errorf("read audio data: %w", err)
	}

	if len(audioData) == 0 {
		return "", fmt.Errorf("audio file is empty")
	}

	if int64(len(audioData)) > MaxAudioSize {
		return "", ErrAudioTooLarge
	}

	objectKey, err := s.generateS3Key(extension)
	if err != nil {
		return "", err
	}

	// Mengunggah audio dengan enkripsi server-side AES-256.
	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:               aws.String(s.bucket),
		Key:                  aws.String(objectKey),
		Body:                 bytes.NewReader(audioData),
		ContentType:          aws.String(contentType),
		ServerSideEncryption: types.ServerSideEncryptionAes256,
	})
	if err != nil {
		return "", fmt.Errorf("upload audio to S3: %w", err)
	}

	return objectKey, nil
}

// Open mengambil audio dari S3 berdasarkan object key.
func (s *S3AudioStorage) Open(
	ctx context.Context,
	key string,
) (io.ReadCloser, error) {
	objectKey, err := s.validateS3Key(key)
	if err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, fmt.Errorf("get audio from S3: %w", err)
	}

	return result.Body, nil
}

// Delete menghapus audio dari S3 berdasarkan object key.
func (s *S3AudioStorage) Delete(
	ctx context.Context,
	key string,
) error {
	objectKey, err := s.validateS3Key(key)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	_, err = s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return fmt.Errorf("delete audio from S3: %w", err)
	}

	return nil
}

// Memastikan S3AudioStorage memenuhi kontrak AudioStorage.
var _ AudioStorage = (*S3AudioStorage)(nil)
