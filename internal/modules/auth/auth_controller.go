package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-crud-app/internal/modules/user"
	"go-crud-app/internal/pkg/response"
	validatorx "go-crud-app/internal/pkg/validator"
)

type AuthController struct {
	AuthService *AuthService
	UserService *user.UserService
}

func NewAuthController(a *AuthService, u *user.UserService) *AuthController {
	return &AuthController{AuthService: a, UserService: u}
}

func (ctl *AuthController) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid body", err.Error())
		return
	}
	if errs := validatorx.Validate(req); errs != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation error", errs)
		return
	}
	u, err := ctl.UserService.Create(user.CreateUserRequest{Name: req.Name, Email: req.Email, Password: req.Password, Role: "user"})
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Registered", user.ToUserResponse(*u))
}

func (ctl *AuthController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid body", err.Error())
		return
	}
	if errs := validatorx.Validate(req); errs != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Validation error", errs)
		return
	}
	token, u, err := ctl.AuthService.Login(req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusOK, "Logged in", gin.H{"token": token, "user": user.ToUserResponse(*u)})
}
