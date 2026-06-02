package post

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-crud-app/internal/pkg/response"
	validatorx "go-crud-app/internal/pkg/validator"
)

type PostController struct{ Service *PostService }

func NewPostController(s *PostService) *PostController { return &PostController{Service: s} }

func (h *PostController) FindAll(c *gin.Context) {
	var q ListPostQuery
	_ = c.ShouldBindQuery(&q)
	posts, next, err := h.Service.FindAll(q.Limit, q.Pointer, q.Search, q.Status)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed", err.Error())
		return
	}
	if q.Limit <= 0 {
		q.Limit = 10
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
	response.SuccessWithMeta(c, http.StatusOK, "success", ToPostResponses(posts), response.Meta{Limit: q.Limit, Pointer: q.Pointer, NextPointer: next, Search: q.Search})
}

func (h *PostController) FindByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	p, err := h.Service.FindByID(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "not found", nil)
		return
	}
	response.Success(c, http.StatusOK, "success", ToPostResponse(*p))
}

func (h *PostController) Create(c *gin.Context) {
	var req CreatePostRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err.Error())
		return
	}
	if errs := validatorx.Validate(req); errs != nil {
		response.Error(c, http.StatusUnprocessableEntity, "validation error", errs)
		return
	}
	image, _ := c.FormFile("image")
	uid := c.GetUint("user_id")
	p, err := h.Service.Create(uid, req, image)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "created", ToPostResponse(*p))
}

func (h *PostController) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req UpdatePostRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err.Error())
		return
	}
	if errs := validatorx.Validate(req); errs != nil {
		response.Error(c, http.StatusUnprocessableEntity, "validation error", errs)
		return
	}
	image, _ := c.FormFile("image")
	p, err := h.Service.Update(uint(id), c.GetUint("user_id"), c.GetString("role"), req, image)
	if err != nil {
		if errors.Is(err, errors.New("forbidden")) || err.Error() == "forbidden" {
			response.Error(c, http.StatusForbidden, "forbidden", nil)
			return
		}
		response.Error(c, http.StatusBadRequest, "failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "updated", ToPostResponse(*p))
}

func (h *PostController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.Service.Delete(uint(id), c.GetUint("user_id"), c.GetString("role")); err != nil {
		if err.Error() == "forbidden" {
			response.Error(c, http.StatusForbidden, "forbidden", nil)
			return
		}
		response.Error(c, http.StatusBadRequest, "failed", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "deleted", nil)
}
