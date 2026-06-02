package user

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-crud-app/internal/pkg/response"
	validatorx "go-crud-app/internal/pkg/validator"
)

type UserController struct {
	Service *UserService
}

func NewUserController(s *UserService) *UserController {
	return &UserController{Service: s}
}

func (ctl *UserController) Create(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid body", err.Error())
		return
	}
	if errs := validatorx.Validate(req); errs != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation error", errs)
		return
	}
	u, err := ctl.Service.Create(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusCreated, "User created", ToUserResponse(*u))
}

func (ctl *UserController) FindAll(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	p64, _ := strconv.ParseUint(c.DefaultQuery("pointer", "0"), 10, 64)
	search := c.Query("search")
	users, next, err := ctl.Service.FindAll(limit, uint(p64), search)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	response.SuccessWithMeta(c, http.StatusOK, "Users fetched", ToUserResponses(users), response.Meta{Limit: limit, Pointer: uint(p64), NextPointer: next, Search: search})
}

func (ctl *UserController) FindByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	u, err := ctl.Service.FindByID(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "User not found", nil)
		return
	}
	response.Success(c, http.StatusOK, "User fetched", ToUserResponse(*u))
}

func (ctl *UserController) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid body", err.Error())
		return
	}
	if errs := validatorx.Validate(req); errs != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation error", errs)
		return
	}
	u, err := ctl.Service.Update(uint(id), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusOK, "User updated", ToUserResponse(*u))
}

func (ctl *UserController) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := ctl.Service.Delete(uint(id)); err != nil {
		response.Error(c, http.StatusNotFound, "User not found", nil)
		return
	}
	response.Success(c, http.StatusOK, "User deleted", nil)
}

func (ctl *UserController) Profile(c *gin.Context) {
	id := c.GetUint("user_id")
	u, err := ctl.Service.FindByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "User not found", nil)
		return
	}
	response.Success(c, http.StatusOK, "Profile fetched", ToUserResponse(*u))
}
