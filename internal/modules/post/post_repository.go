package post

import "gorm.io/gorm"

type PostRepository struct{ DB *gorm.DB }

func NewPostRepository(db *gorm.DB) *PostRepository { return &PostRepository{DB: db} }

func (r *PostRepository) Create(p *Post) error { return r.DB.Create(p).Error }
func (r *PostRepository) FindByID(id uint) (*Post, error) { var p Post; err := r.DB.First(&p, id).Error; return &p, err }
func (r *PostRepository) FindBySlug(slug string) (*Post, error) { var p Post; err := r.DB.Where("slug = ?", slug).First(&p).Error; return &p, err }
func (r *PostRepository) Update(p *Post) error { return r.DB.Save(p).Error }
func (r *PostRepository) Delete(p *Post) error { return r.DB.Delete(p).Error }

func (r *PostRepository) Search(limit int, pointer uint, search, status string) ([]Post, *uint, error) {
	var posts []Post
	q := r.DB.Model(&Post{}).Order("id ASC")
	if pointer > 0 { q = q.Where("id > ?", pointer) }
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("title LIKE ? OR slug LIKE ? OR content LIKE ?", like, like, like)
	}
	if status != "" { q = q.Where("status = ?", status) }
	if limit <= 0 { limit = 10 }
	if limit > 100 { limit = 100 }
	err := q.Limit(limit + 1).Find(&posts).Error
	if err != nil { return nil, nil, err }
	var next *uint
	if len(posts) > limit { last := posts[limit-1].ID; next = &last; posts = posts[:limit] }
	return posts, next, nil
}
