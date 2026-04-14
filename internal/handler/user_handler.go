package handler

import (
	"strconv"

	"goTemplate/internal/dto"
	"goTemplate/internal/service"
	"goTemplate/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetUser returns a user by ID
// @Summary Get user by ID
// @Tags Users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} dto.User
// @Router /api/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	user, err := h.userService.GetUser(int(id))
	if err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, user)
}

// GetUsers returns all users with pagination
// @Summary Get all users
// @Tags Users
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {array} dto.User
// @Router /api/users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	users, err := h.userService.GetUsers(limit, offset)
	if err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, users)
}

// GetMe returns the current authenticated user
// @Summary Get current user
// @Tags Users
// @Produce json
// @Security Bearer
// @Success 200 {object} dto.User
// @Router /api/users/me [get]
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	user, err := h.userService.GetUser(userID.(int))
	if err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, user)
}

// UpdateUser updates a user's information
// @Summary Update user
// @Tags Users
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "User ID"
// @Param request body dto.UpdateUserRequest true "Update info"
// @Success 200 {object} dto.User
// @Router /api/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	// Check if user is updating their own account
	if !utils.CheckUserID(c, int(id)) {
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	user, err := h.userService.UpdateUser(int(id), &req)
	if err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, user)
}

// ChangePassword changes a user's password
// @Summary Change password
// @Tags Users
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "User ID"
// @Param request body dto.ChangePasswordRequest true "Password change info"
// @Success 200
// @Router /api/users/{id}/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	// Check if user is updating their own account
	if !utils.CheckUserID(c, int(id)) {
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	if err := h.userService.ChangePassword(int(id), &req); err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Password changed successfully"})
}

// DeleteUser deletes a user
// @Summary Delete user
// @Tags Users
// @Produce json
// @Security Bearer
// @Param id path int true "User ID"
// @Success 200
// @Router /api/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	// Check if user is deleting their own account
	if !utils.CheckUserID(c, int(id)) {
		return
	}

	if err := h.userService.DeleteUser(int(id)); err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "User deleted successfully"})
}

// Login handles user login
// @Summary User login
// @Tags Users
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} dto.AuthResponse
// @Router /api/users/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	resp, err := h.userService.Login(&req)
	if err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, resp)
}

// Register handles user registration
// @Summary User registration
// @Tags Users
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration info"
// @Success 200 {object} dto.AuthResponse
// @Router /api/users/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.InputInvalidResponse(c)
		return
	}

	resp, err := h.userService.Register(&req)
	if err != nil {
		utils.FailedResponse(c, -1, err.Error())
		return
	}

	utils.SuccessResponse(c, resp)
}
