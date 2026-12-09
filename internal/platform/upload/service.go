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
	MaxAvatarSize   = 5 << 20
	DefaultDir      = "uploads"
	PublicURLPrefix = "/uploads"
)

var ErrInvalidImage = errors.New("avatar must be a JPEG, PNG, or WebP image up to 5 MB")

type Service struct {
	root string
}

func NewService() *Service {
	return &Service{root: DefaultDir}
}

func (s *Service) SaveAvatar(ctx context.Context, userID int, source io.Reader) (string, error) {
	if userID <= 0 {
		return "", fmt.Errorf("user id must be positive")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(source, MaxAvatarSize+1))
	if err != nil {
		return "", fmt.Errorf("read avatar: %w", err)
	}
	if len(data) == 0 || len(data) > MaxAvatarSize {
		return "", ErrInvalidImage
	}
	contentType := http.DetectContentType(data)
	extension := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
	}[strings.Split(contentType, ";")[0]]
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		extension = ".webp"
	}
	if extension == "" {
		return "", ErrInvalidImage
	}
	var randomName [16]byte
	if _, err := rand.Read(randomName[:]); err != nil {
		return "", fmt.Errorf("generate avatar filename: %w", err)
	}
	directory := filepath.Join(s.root, "users", fmt.Sprint(userID))
	if err := os.MkdirAll(directory, 0755); err != nil {
		return "", fmt.Errorf("create avatar directory: %w", err)
	}
	filename := hex.EncodeToString(randomName[:]) + extension
	path := filepath.Join(directory, filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", fmt.Errorf("store avatar: %w", err)
	}
	return "/uploads/users/" + fmt.Sprint(userID) + "/" + filename, nil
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
