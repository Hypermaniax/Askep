package storage

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrFileTooLarge  = errors.New("ukuran file terlalu besar")
	ErrInvalidFormat = errors.New("format file tidak didukung")
	ErrInvalidPath   = errors.New("path file tidak valid")
)

var allowedExt = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"application/pdf": ".pdf",
}

type Store struct {
	root     string
	maxBytes int64
}

func NewStore(root string, maxMB int) (*Store, error) {
	if strings.TrimSpace(root) == "" || maxMB < 1 {
		return nil, errors.New("konfigurasi storage tidak valid")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve upload dir: %w", err)
	}
	if err := os.MkdirAll(absRoot, 0o700); err != nil {
		return nil, fmt.Errorf("membuat upload dir: %w", err)
	}
	return &Store{root: absRoot, maxBytes: int64(maxMB) << 20}, nil
}

func (s *Store) MaxBytes() int64 {
	return s.maxBytes
}

func (s *Store) Save(prefix string, data []byte) (string, string, int64, error) {
	if int64(len(data)) == 0 {
		return "", "", 0, ErrInvalidFormat
	}
	if int64(len(data)) > s.maxBytes {
		return "", "", 0, ErrFileTooLarge
	}
	mime := http.DetectContentType(data)
	ext, ok := allowedExt[mime]
	if !ok {
		return "", "", 0, ErrInvalidFormat
	}
	cleanPrefix := filepath.Clean(prefix)
	if cleanPrefix == "." || strings.HasPrefix(cleanPrefix, "..") || filepath.IsAbs(cleanPrefix) {
		return "", "", 0, ErrInvalidPath
	}
	dir := filepath.Join(s.root, cleanPrefix)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", 0, fmt.Errorf("membuat folder upload: %w", err)
	}
	name := uuid.NewString() + ext
	absPath := filepath.Join(dir, name)
	file, err := os.OpenFile(absPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", "", 0, fmt.Errorf("menulis file upload: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(absPath)
		return "", "", 0, fmt.Errorf("menulis file upload: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(absPath)
		return "", "", 0, fmt.Errorf("menutup file upload: %w", err)
	}
	relPath := filepath.ToSlash(filepath.Join(cleanPrefix, name))
	return relPath, mime, int64(len(data)), nil
}

func (s *Store) Path(relPath string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(relPath))
	if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", ErrInvalidPath
	}
	return filepath.Join(s.root, clean), nil
}

func (s *Store) Remove(relPath string) error {
	absPath, err := s.Path(relPath)
	if err != nil {
		return err
	}
	if err := os.Remove(absPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("menghapus file upload: %w", err)
	}
	return nil
}

func SanitizeFilename(name string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	var builder strings.Builder
	for _, r := range base {
		if r < 0x20 || r == 0x7f || r == '/' || r == '\\' {
			continue
		}
		builder.WriteRune(r)
	}
	clean := strings.TrimSpace(builder.String())
	if clean == "" || clean == "." || clean == ".." {
		return "dokumen"
	}
	if len(clean) > 200 {
		clean = clean[len(clean)-200:]
	}
	return clean
}
