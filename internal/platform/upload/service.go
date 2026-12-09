package upload

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	MaxUploadSize   int64 = 20 << 20
	MaxAvatarSize   int64 = 5 << 20
	DefaultDir            = "uploads"
	PublicURLPrefix       = "/uploads"
)

var (
	ErrInvalidFile  = errors.New("file type is not allowed or file exceeds the configured size limit")
	ErrInvalidImage = errors.New("avatar must be a JPEG, PNG, or WebP image up to 5 MB")
)

type Policy struct {
	MaxSize           int64
	AllowedMediaTypes []string
}

type File struct {
	URL       string `json:"url"`
	MediaType string `json:"media_type"`
	Size      int64  `json:"size"`
}

type Service struct {
	root string
}

func NewService() *Service {
	return &Service{root: DefaultDir}
}

// Upload stores a file under a server-selected category and owner ID. The
// category is one path segment; callers control accepted types and size.
func (s *Service) Upload(ctx context.Context, category string, ownerID int, source io.Reader, policy Policy) (File, error) {
	if !validCategory(category) || ownerID <= 0 || policy.MaxSize <= 0 || policy.MaxSize > MaxUploadSize || len(policy.AllowedMediaTypes) == 0 {
		return File{}, errors.New("invalid upload policy or owner")
	}
	if err := ctx.Err(); err != nil {
		return File{}, err
	}
	data, err := io.ReadAll(io.LimitReader(source, policy.MaxSize+1))
	if err != nil {
		return File{}, fmt.Errorf("read uploaded file: %w", err)
	}
	if len(data) == 0 || int64(len(data)) > policy.MaxSize {
		return File{}, ErrInvalidFile
	}
	mediaType := detectMediaType(data)
	extension, supported := extensions[mediaType]
	if !supported || !allowed(mediaType, policy.AllowedMediaTypes) {
		return File{}, ErrInvalidFile
	}

	var randomName [16]byte
	if _, err := rand.Read(randomName[:]); err != nil {
		return File{}, fmt.Errorf("generate uploaded filename: %w", err)
	}
	directory := filepath.Join(s.root, category, fmt.Sprint(ownerID))
	if err := os.MkdirAll(directory, 0755); err != nil {
		return File{}, fmt.Errorf("create upload directory: %w", err)
	}
	filename := hex.EncodeToString(randomName[:]) + extension
	if err := os.WriteFile(filepath.Join(directory, filename), data, 0644); err != nil {
		return File{}, fmt.Errorf("store uploaded file: %w", err)
	}
	url := PublicURLPrefix + "/" + category + "/" + fmt.Sprint(ownerID) + "/" + filename
	return File{URL: url, MediaType: mediaType, Size: int64(len(data))}, nil
}

// SaveAvatar is a convenience wrapper for the user module. Other modules can
// call Upload directly with their own policy and category.
func (s *Service) SaveAvatar(ctx context.Context, userID int, source io.Reader) (string, error) {
	file, err := s.Upload(ctx, "avatars", userID, source, Policy{
		MaxSize:           MaxAvatarSize,
		AllowedMediaTypes: []string{"image/jpeg", "image/png", "image/webp"},
	})
	if errors.Is(err, ErrInvalidFile) {
		return "", ErrInvalidImage
	}
	if err != nil {
		return "", err
	}
	return file.URL, nil
}

func (s *Service) Delete(url string) error {
	const prefix = PublicURLPrefix + "/"
	if !strings.HasPrefix(url, prefix) {
		return nil
	}
	relative := filepath.Clean(strings.TrimPrefix(url, prefix))
	if relative == "." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		return errors.New("invalid upload path")
	}
	root, err := filepath.Abs(s.root)
	if err != nil {
		return fmt.Errorf("resolve upload directory: %w", err)
	}
	path := filepath.Join(root, relative)
	resolved, err := filepath.Rel(root, path)
	if err != nil || resolved == ".." || strings.HasPrefix(resolved, ".."+string(filepath.Separator)) {
		return errors.New("invalid upload path")
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove old upload: %w", err)
	}
	return nil
}

var extensions = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/gif":       ".gif",
	"image/webp":      ".webp",
	"application/pdf": ".pdf",
	"text/plain":      ".txt",
}

func detectMediaType(data []byte) string {
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image/webp"
	}
	sample := data
	if len(sample) > 512 {
		sample = sample[:512]
	}
	return strings.Split(http.DetectContentType(sample), ";")[0]
}

func allowed(mediaType string, allowedTypes []string) bool {
	for _, candidate := range allowedTypes {
		if strings.EqualFold(strings.TrimSpace(candidate), mediaType) {
			return true
		}
	}
	return false
}

func validCategory(category string) bool {
	if category == "" {
		return false
	}
	for _, char := range category {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_') {
			return false
		}
	}
	return true
}
