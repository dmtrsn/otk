package storage

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

var allowedExtensions = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
}

type Local struct {
	root     string
	maxBytes int64
}

func NewLocal(root string, maxBytes int64) (*Local, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("путь загрузок: %w", err)
	}
	if err := os.MkdirAll(absolute, 0750); err != nil {
		return nil, fmt.Errorf("каталог загрузок: %w", err)
	}
	return &Local{root: absolute, maxBytes: maxBytes}, nil
}

func (l *Local) Save(ctx context.Context, file ports.UploadFile) (domain.Upload, error) {
	originalName := filepath.Base(strings.TrimSpace(file.Name))
	extension := strings.ToLower(filepath.Ext(originalName))
	if !allowedExtensions[extension] {
		return domain.Upload{}, fmt.Errorf("%w: разрешены изображения, PDF и документы Office", domain.ErrValidation)
	}
	if file.Size <= 0 || file.Size > l.maxBytes {
		return domain.Upload{}, fmt.Errorf("%w: файл превышает допустимый размер", domain.ErrValidation)
	}

	now := time.Now()
	relativeDirectory := filepath.Join(now.Format("2006"), now.Format("01"))
	directory := filepath.Join(l.root, relativeDirectory)
	if err := os.MkdirAll(directory, 0750); err != nil {
		return domain.Upload{}, fmt.Errorf("каталог файла: %w", err)
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return domain.Upload{}, fmt.Errorf("имя файла: %w", err)
	}
	name := hex.EncodeToString(random) + extension
	target := filepath.Join(directory, name)
	temporary, err := os.CreateTemp(directory, ".upload-*")
	if err != nil {
		return domain.Upload{}, fmt.Errorf("временный файл: %w", err)
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)

	reader := bufio.NewReader(io.LimitReader(file.Reader, l.maxBytes+1))
	header, err := reader.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		_ = temporary.Close()
		return domain.Upload{}, fmt.Errorf("чтение файла: %w", err)
	}
	detected := http.DetectContentType(header)
	if !validContentType(extension, detected) {
		_ = temporary.Close()
		return domain.Upload{}, fmt.Errorf("%w: содержимое файла не соответствует расширению", domain.ErrValidation)
	}

	written, err := copyWithContext(ctx, temporary, reader)
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return domain.Upload{}, fmt.Errorf("сохранение файла: %w", err)
	}
	if written > l.maxBytes {
		return domain.Upload{}, fmt.Errorf("%w: файл превышает допустимый размер", domain.ErrValidation)
	}
	if err := os.Chmod(temporaryName, 0640); err != nil {
		return domain.Upload{}, fmt.Errorf("права файла: %w", err)
	}
	if err := os.Rename(temporaryName, target); err != nil {
		return domain.Upload{}, fmt.Errorf("публикация файла: %w", err)
	}

	url := "/uploads/" + filepath.ToSlash(filepath.Join(relativeDirectory, name))
	contentType := mime.TypeByExtension(extension)
	if contentType == "" {
		contentType = detected
	}
	return domain.Upload{URL: url, Name: originalName, MIMEType: contentType, Size: written}, nil
}

func (l *Local) List(_ context.Context) ([]domain.Upload, error) {
	files := make([]domain.Upload, 0)
	err := filepath.WalkDir(l.root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			return nil
		}
		extension := strings.ToLower(filepath.Ext(name))
		if !allowedExtensions[extension] {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(l.root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		contentType := mime.TypeByExtension(extension)
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		files = append(files, domain.Upload{
			URL: "/uploads/" + relative, Name: name, MIMEType: contentType,
			Size: info.Size(), CreatedAt: info.ModTime(),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("список файлов: %w", err)
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].CreatedAt.After(files[j].CreatedAt)
	})
	return files, nil
}

func (l *Local) Delete(_ context.Context, url string) error {
	const prefix = "/uploads/"
	if !strings.HasPrefix(url, prefix) {
		return domain.ErrValidation
	}
	relative := filepath.Clean(strings.TrimPrefix(url, prefix))
	target := filepath.Join(l.root, relative)
	if !strings.HasPrefix(target, l.root+string(os.PathSeparator)) {
		return domain.ErrValidation
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("удаление файла: %w", err)
	}
	return nil
}

func validContentType(extension, detected string) bool {
	switch extension {
	case ".jpg", ".jpeg":
		return detected == "image/jpeg"
	case ".png":
		return detected == "image/png"
	case ".webp":
		return detected == "image/webp" || detected == "application/octet-stream"
	case ".gif":
		return detected == "image/gif"
	case ".pdf":
		return detected == "application/pdf"
	case ".doc", ".xls":
		return detected == "application/octet-stream" || detected == "application/x-ole-storage"
	case ".docx", ".xlsx":
		return detected == "application/zip"
	default:
		return false
	}
}

func copyWithContext(ctx context.Context, target io.Writer, source io.Reader) (int64, error) {
	buffer := make([]byte, 32<<10)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		read, readErr := source.Read(buffer)
		if read > 0 {
			written, writeErr := target.Write(buffer[:read])
			total += int64(written)
			if writeErr != nil {
				return total, writeErr
			}
			if written != read {
				return total, io.ErrShortWrite
			}
		}
		if errors.Is(readErr, io.EOF) {
			return total, nil
		}
		if readErr != nil {
			return total, readErr
		}
	}
}
