package service

import (
	"fmt"
	"goTemplate/internal/repository/user"

	"goTemplate/internal/dto"
	"goTemplate/internal/utils"
)

type UserService struct {
	userRepo  *user.UserRepository
	jwtSecret string
}

func NewUserService(userRepo *user.UserRepository, jwtSecret string) *UserService {
	return &UserService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

// GetUser returns a user by ID
func (s *UserService) GetUser(id int) (*dto.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return user.ToUser(), nil
}

// GetUsers returns all users with pagination
func (s *UserService) GetUsers(limit, offset int) ([]dto.User, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	users, err := s.userRepo.FindAll(limit, offset)
	if err != nil {
		return nil, err
	}

	result := make([]dto.User, len(users))
	for i, user := range users {
		result[i] = *user.ToUser()
	}

	return result, nil
}

// UpdateUser updates a user's information
func (s *UserService) UpdateUser(id int, req *dto.UpdateUserRequest) (*dto.User, error) {
	updates := make(map[string]interface{})

	if req.Email != nil {
		// Check if email is already taken by another user
		existingUser, err := s.userRepo.FindByEmail(*req.Email)
		if err == nil && existingUser.ID != id {
			return nil, fmt.Errorf("email already exists")
		}
		updates["email"] = *req.Email
	}

	if len(updates) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	updatedUser, err := s.userRepo.Update(id, updates)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return updatedUser.ToUser(), nil
}

// ChangePassword changes a user's password
func (s *UserService) ChangePassword(id int, req *dto.ChangePasswordRequest) error {
	// Get current user
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Verify old password
	if !utils.CheckPasswordHash(req.OldPassword, user.PasswordHash) {
		return fmt.Errorf("invalid old password")
	}

	// Hash new password
	newPasswordHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password")
	}

	// Update password
	updates := map[string]interface{}{
		"password_hash": newPasswordHash,
	}

	_, err = s.userRepo.Update(id, updates)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(id int) error {
	if err := s.userRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// Login authenticates a user and returns a JWT token
func (s *UserService) Login(req *dto.LoginRequest) (*dto.AuthResponse, error) {
	// Find user by username
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	// Check password
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, fmt.Errorf("invalid username or password")
	}

	// Generate JWT token
	token, err := utils.GenerateJWTToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token")
	}

	return &dto.AuthResponse{
		Token: token,
		User:  *user.ToUserSummary(),
	}, nil
}

// Register creates a new user account
func (s *UserService) Register(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Check if username exists
	if _, err := s.userRepo.FindByUsername(req.Username); err == nil {
		return nil, fmt.Errorf("username already exists")
	}

	// Check if email exists
	if _, err := s.userRepo.FindByEmail(req.Email); err == nil {
		return nil, fmt.Errorf("email already exists")
	}

	// Hash password
	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password")
	}

	// Create user
	newUser := &dto.PostgRESTUser{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: passwordHash,
		Role:         "user",
	}

	createdUser, err := s.userRepo.Create(newUser)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate JWT token
	token, err := utils.GenerateJWTToken(createdUser.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token")
	}

	return &dto.AuthResponse{
		Token: token,
		User:  *createdUser.ToUserSummary(),
	}, nil
}
