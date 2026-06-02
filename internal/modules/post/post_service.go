package post

import (
	"errors"
	"fmt"
	"mime/multipart"
	"regexp"
	"strings"
	"time"

	"go-crud-app/config"
	"go-crud-app/internal/pkg/storage"
	"gorm.io/gorm"
)

type PostService struct {
	Repo *PostRepository
	Cfg  config.Config
}

func NewPostService(repo *PostRepository, cfg config.Config) *PostService {
	return &PostService{Repo: repo, Cfg: cfg}
}

func (s *PostService) Create(userID uint, req CreatePostRequest, image *multipart.FileHeader) (*Post, error) {
	status := req.Status
	if status == "" {
		status = "draft"
	}
	p := &Post{UserID: userID, Title: req.Title, Slug: s.uniqueSlug(req.Title), Content: req.Content, Status: status}
	if status == "published" {
		now := time.Now()
		p.PublishedAt = &now
	}
	if image != nil {
		saved, err := storage.SavePublicImage(s.Cfg, image, "posts")
		if err != nil {
			return nil, err
		}
		p.ImagePath, p.ImageURL = saved.Path, saved.URL
	}
	return p, s.Repo.Create(p)
}

func (s *PostService) FindAll(limit int, pointer uint, search, status string) ([]Post, *uint, error) {
	return s.Repo.Search(limit, pointer, search, status)
}

func (s *PostService) FindByID(id uint) (*Post, error) {
	return s.Repo.FindByID(id)
}

func (s *PostService) Update(id uint, userID uint, role string, req UpdatePostRequest, image *multipart.FileHeader) (*Post, error) {
	p, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if role != "admin" && p.UserID != userID {
		return nil, errors.New("forbidden")
	}
	if req.Title != "" {
		p.Title = req.Title
		p.Slug = s.uniqueSlug(req.Title)
	}
	if req.Content != "" {
		p.Content = req.Content
	}
	if req.Status != "" {
		p.Status = req.Status
		if req.Status == "published" && p.PublishedAt == nil {
			now := time.Now()
			p.PublishedAt = &now
		}
		if req.Status == "draft" {
			p.PublishedAt = nil
		}
	}
	if image != nil {
		storage.Delete(p.ImagePath)
		saved, err := storage.SavePublicImage(s.Cfg, image, "posts")
		if err != nil {
			return nil, err
		}
		p.ImagePath, p.ImageURL = saved.Path, saved.URL
	}
	return p, s.Repo.Update(p)
}

func (s *PostService) Delete(id uint, userID uint, role string) error {
	p, err := s.Repo.FindByID(id)
	if err != nil {
		return err
	}
	if role != "admin" && p.UserID != userID {
		return errors.New("forbidden")
	}
	storage.Delete(p.ImagePath)
	return s.Repo.Delete(p)
}

func (s *PostService) uniqueSlug(title string) string {
	base := slugify(title)
	if base == "" {
		base = "post"
	}
	slug := base
	for i := 2; ; i++ {
		_, err := s.Repo.FindBySlug(slug)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}
