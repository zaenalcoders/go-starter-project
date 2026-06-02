package storage

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go-crud-app/config"
)

var allowed = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type SavedFile struct {
	Path string
	URL  string
}

func SavePublicImage(cfg config.Config, file *multipart.FileHeader, dir string) (*SavedFile, error) {
	if file == nil { return nil, nil }
	max := int64(cfg.MaxUploadMB) * 1024 * 1024
	if file.Size > max { return nil, fmt.Errorf("image too large, max %dMB", cfg.MaxUploadMB) }

	opened, err := file.Open()
	if err != nil { return nil, err }
	defer opened.Close()

	buf := make([]byte, 512)
	n, _ := opened.Read(buf)
	contentType := http.DetectContentType(buf[:n])
	ext, ok := allowed[contentType]
	if !ok { return nil, fmt.Errorf("invalid image type") }
	if _, err := opened.Seek(0, 0); err != nil { return nil, err }

	name := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	rel := filepath.Join(dir, name)
	fullDir := filepath.Join(cfg.StoragePublicPath, dir)
	fullPath := filepath.Join(cfg.StoragePublicPath, rel)
	if err := os.MkdirAll(fullDir, 0755); err != nil { return nil, err }

	dst, err := os.Create(fullPath)
	if err != nil { return nil, err }
	defer dst.Close()
	if _, err := dst.ReadFrom(opened); err != nil { return nil, err }

	url := strings.TrimRight(cfg.StoragePublicURL, "/") + "/" + filepath.ToSlash(rel)
	return &SavedFile{Path: filepath.ToSlash(fullPath), URL: url}, nil
}

func Delete(path string) {
	if path != "" { _ = os.Remove(path) }
}
