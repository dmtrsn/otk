package storage_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/platform/storage"
)

func TestLocalListReturnsSavedFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	store, err := storage.NewLocal(root, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := store.Save(context.Background(), ports.UploadFile{
		Name: "photo.png", ContentType: "image/png", Size: 68,
		Reader: bytes.NewReader(pngBytes()),
	})
	if err != nil {
		t.Fatal(err)
	}
	files, err := store.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("List() len = %d, want 1", len(files))
	}
	if files[0].URL != saved.URL {
		t.Fatalf("List()[0].URL = %q, want %q", files[0].URL, saved.URL)
	}
	if filepath.Ext(files[0].Name) != ".png" {
		t.Fatalf("List()[0].Name = %q, want .png extension", files[0].Name)
	}
	if files[0].Size != saved.Size {
		t.Fatalf("List()[0].Size = %d, want %d", files[0].Size, saved.Size)
	}
}

func TestLocalSavePreservesTransparentPNG(t *testing.T) {
	root := t.TempDir()
	store, err := storage.NewLocal(root, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	original := transparentPNGBytes(t)

	saved, err := store.Save(context.Background(), ports.UploadFile{
		Name: "site-logo.png", ContentType: "image/png", Size: int64(len(original)),
		Reader: bytes.NewReader(original),
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.MIMEType != "image/png" || filepath.Ext(saved.URL) != ".png" {
		t.Fatalf("saved PNG metadata = %#v", saved)
	}
	stored, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(saved.URL, "/uploads/"))))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, original) {
		t.Fatal("stored PNG differs from the uploaded source")
	}
}

func pngBytes() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
		0x00, 0x00, 0x03, 0x00, 0x01, 0x00, 0x05, 0xfe,
		0xd4, 0xef, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45,
		0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
}

func transparentPNGBytes(t *testing.T) []byte {
	t.Helper()
	image := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	image.SetNRGBA(0, 0, color.NRGBA{R: 12, G: 34, B: 56, A: 128})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}
