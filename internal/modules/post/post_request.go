package post

type CreatePostRequest struct {
	Title   string `form:"title" json:"title" validate:"required,min=3,max=150"`
	Content string `form:"content" json:"content" validate:"required,min=10"`
	Status  string `form:"status" json:"status" validate:"omitempty,oneof=draft published"`
}

type UpdatePostRequest struct {
	Title   string `form:"title" json:"title" validate:"omitempty,min=3,max=150"`
	Content string `form:"content" json:"content" validate:"omitempty,min=10"`
	Status  string `form:"status" json:"status" validate:"omitempty,oneof=draft published"`
}

type ListPostQuery struct {
	Limit   int    `form:"limit"`
	Pointer uint   `form:"pointer"`
	Search  string `form:"search"`
	Status  string `form:"status"`
}
