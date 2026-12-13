package storage

import (
	"context"
	"errors"
	"io"
)

const MaxAudioSize int64 = 10 << 20

var (
	ErrAudioTooLarge    = errors.New("audio file exceeds maximum size")
	ErrInvalidAudioKey  = errors.New("invalid audio object key")
	ErrInvalidExtension = errors.New("unsupported audio extension")
)

// AudioStorage mendefinisikan operasi penyimpanan file audio.
type AudioStorage interface {
	Save(ctx context.Context, source io.Reader, extension string) (string, error)
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}
