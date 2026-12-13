package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalAudioStorage struct {
	rootDir string
}

// NewLocalAudioStorage membuat penyimpanan audio lokal.
func NewLocalAudioStorage(rootDir string) (*LocalAudioStorage, error) {
	rootDir = strings.TrimSpace(rootDir)
	if rootDir == "" {
		return nil, errors.New("audio storage directory is required")
	}

	absolutePath, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(absolutePath, 0750); err != nil {
		return nil, err
	}

	return &LocalAudioStorage{
		rootDir: absolutePath,
	}, nil
}

// contextReader menghentikan pembacaan ketika context dibatalkan.
type contextReader struct {
	ctx    context.Context
	source io.Reader
}

// Read membaca data selama context masih aktif.
func (r *contextReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.source.Read(data)
}

// generateObjectKey membuat nama objek audio yang unik.
func generateObjectKey(extension string) (string, error) {
	var randomBytes [16]byte

	if _, err := rand.Read(randomBytes[:]); err != nil {
		return "", err
	}

	fileName := hex.EncodeToString(randomBytes[:]) + extension

	return filepath.ToSlash(filepath.Join("audio", fileName)), nil
}

// validateExtension memastikan ekstensi file termasuk format audio yang didukung.
func validateExtension(extension string) (string, error) {
	extension = strings.ToLower(strings.TrimSpace(extension))

	switch extension {
	case ".webm", ".wav", ".mp3", ".m4a", ".ogg":
		return extension, nil
	default:
		return "", ErrInvalidExtension
	}
}

// resolvePath memastikan object key tidak mengakses direktori di luar root storage.
func (s *LocalAudioStorage) resolvePath(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", ErrInvalidAudioKey
	}

	relativePath := filepath.Clean(filepath.FromSlash(key))
	if !filepath.IsLocal(relativePath) {
		return "", ErrInvalidAudioKey
	}

	return filepath.Join(s.rootDir, relativePath), nil
}

// Save menyimpan audio dan mengembalikan object key.
func (s *LocalAudioStorage) Save(
	ctx context.Context,
	source io.Reader,
	extension string,
) (string, error) {
	if source == nil {
		return "", errors.New("audio source is required")
	}

	extension, err := validateExtension(extension)
	if err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	objectKey, err := generateObjectKey(extension)
	if err != nil {
		return "", err
	}

	destination, err := s.resolvePath(objectKey)
	if err != nil {
		return "", err
	}

	destinationDir := filepath.Dir(destination)
	if err := os.MkdirAll(destinationDir, 0750); err != nil {
		return "", err
	}

	temporaryFile, err := os.CreateTemp(destinationDir, ".audio-upload-*")
	if err != nil {
		return "", err
	}

	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)

	written, err := io.Copy(
		temporaryFile,
		io.LimitReader(&contextReader{
			ctx:    ctx,
			source: source,
		}, MaxAudioSize+1),
	)
	if err != nil {
		temporaryFile.Close()
		return "", err
	}

	if written > MaxAudioSize {
		temporaryFile.Close()
		return "", ErrAudioTooLarge
	}

	if err := temporaryFile.Close(); err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	if err := os.Rename(temporaryPath, destination); err != nil {
		return "", err
	}

	return objectKey, nil
}

// Open membuka file audio berdasarkan object key.
func (s *LocalAudioStorage) Open(
	ctx context.Context,
	key string,
) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	filePath, err := s.resolvePath(key)
	if err != nil {
		return nil, err
	}

	return os.Open(filePath)
}

// Delete menghapus file audio berdasarkan object key.
func (s *LocalAudioStorage) Delete(
	ctx context.Context,
	key string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	filePath, err := s.resolvePath(key)
	if err != nil {
		return err
	}

	err = os.Remove(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}
