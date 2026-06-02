package user

import "gorm.io/gorm"

type UserRepository struct{ DB *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) Create(u *User) error {
	return r.DB.Create(u).Error
}

func (r *UserRepository) FindByID(id uint) (*User, error) {
	var u User
	err := r.DB.First(&u, id).Error
	return &u, err
}

func (r *UserRepository) FindByEmail(email string) (*User, error) {
	var u User
	err := r.DB.Where("email = ?", email).First(&u).Error
	return &u, err
}

func (r *UserRepository) Update(u *User) error {
	return r.DB.Save(u).Error
}

func (r *UserRepository) Delete(u *User) error {
	return r.DB.Delete(u).Error
}

func (r *UserRepository) Search(limit int, pointer uint, search string) ([]User, *uint, error) {
	var users []User
	q := r.DB.Model(&User{}).Order("id ASC")
	if pointer > 0 {
		q = q.Where("id > ?", pointer)
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("name LIKE ? OR email LIKE ?", like, like)
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	// Ambil limit + 1 untuk mengetahui ada halaman berikutnya.
	err := q.Limit(limit + 1).Find(&users).Error
	if err != nil {
		return nil, nil, err
	}
	var next *uint
	if len(users) > limit {
		last := users[limit-1].ID
		next = &last
		users = users[:limit]
	}
	return users, next, nil
}
