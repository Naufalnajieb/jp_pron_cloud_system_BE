package storage

import (
	"context"
	"io"
	"strings"
	"testing"
)

// TestSaveAndOpenAudio memastikan audio dapat disimpan dan dibaca kembali.
func TestSaveAndOpenAudio(t *testing.T) {
	audioStorage, err := NewLocalAudioStorage(t.TempDir())
	if err != nil {
		t.Fatalf("create local audio storage: %v", err)
	}

	expectedContent := "sample audio content"

	key, err := audioStorage.Save(
		context.Background(),
		strings.NewReader(expectedContent),
		".webm",
	)
	if err != nil {
		t.Fatalf("save audio: %v", err)
	}

	if !strings.HasPrefix(key, "audio/") {
		t.Errorf("expected audio object key, got %q", key)
	}

	file, err := audioStorage.Open(context.Background(), key)
	if err != nil {
		t.Fatalf("open audio: %v", err)
	}
	defer file.Close()

	actualContent, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("read audio: %v", err)
	}

	if string(actualContent) != expectedContent {
		t.Errorf("expected %q, got %q", expectedContent, string(actualContent))
	}
}

// TestDeleteAudio memastikan file audio dapat dihapus.
func TestDeleteAudio(t *testing.T) {
	audioStorage, err := NewLocalAudioStorage(t.TempDir())
	if err != nil {
		t.Fatalf("create local audio storage: %v", err)
	}

	key, err := audioStorage.Save(
		context.Background(),
		strings.NewReader("sample audio"),
		".webm",
	)
	if err != nil {
		t.Fatalf("save audio: %v", err)
	}

	if err := audioStorage.Delete(context.Background(), key); err != nil {
		t.Fatalf("delete audio: %v", err)
	}

	_, err = audioStorage.Open(context.Background(), key)
	if err == nil {
		t.Error("expected error when opening deleted audio")
	}
}

// TestOpenRejectsPathTraversal memastikan object key tidak dapat keluar dari root storage.
func TestOpenRejectsPathTraversal(t *testing.T) {
	audioStorage, err := NewLocalAudioStorage(t.TempDir())
	if err != nil {
		t.Fatalf("create local audio storage: %v", err)
	}

	_, err = audioStorage.Open(context.Background(), "../outside.webm")
	if err == nil {
		t.Error("expected invalid audio key error")
	}
}
