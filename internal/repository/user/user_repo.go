package user

import (
	"encoding/json"
	"fmt"
	"goTemplate/internal/client"
	"goTemplate/internal/dto"
)

type UserRepository struct {
	postgrest *client.PostgRESTClient
}

func NewUserRepository(postgrest *client.PostgRESTClient) *UserRepository {
	return &UserRepository{
		postgrest: postgrest,
	}
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id int) (*dto.PostgRESTUser, error) {
	filters := map[string]string{
		"id": fmt.Sprintf("eq.%d", id),
	}

	data, err := r.postgrest.GetSingle("/users", filters)
	if err != nil {
		return nil, err
	}

	var user dto.PostgRESTUser
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// FindByUsername finds a user by username
func (r *UserRepository) FindByUsername(username string) (*dto.PostgRESTUser, error) {
	filters := map[string]string{
		"username": fmt.Sprintf("eq.%s", username),
	}

	data, err := r.postgrest.GetSingle("/users", filters)
	if err != nil {
		return nil, err
	}

	var user dto.PostgRESTUser
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(email string) (*dto.PostgRESTUser, error) {
	filters := map[string]string{
		"email": fmt.Sprintf("eq.%s", email),
	}

	data, err := r.postgrest.GetSingle("/users", filters)
	if err != nil {
		return nil, err
	}

	var user dto.PostgRESTUser
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// FindAll returns all users
func (r *UserRepository) FindAll(limit, offset int) ([]dto.PostgRESTUser, error) {
	filters := map[string]string{
		"order":  "created_at.desc",
		"limit":  fmt.Sprintf("%d", limit),
		"offset": fmt.Sprintf("%d", offset),
	}

	data, err := r.postgrest.Get("/users", filters)
	if err != nil {
		return nil, err
	}

	var users []dto.PostgRESTUser
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, err
	}

	return users, nil
}

// Create creates a new user
func (r *UserRepository) Create(user *dto.PostgRESTUser) (*dto.PostgRESTUser, error) {
	// Prepare data for insertion
	data := map[string]interface{}{
		"username":      user.Username,
		"email":         user.Email,
		"password_hash": user.PasswordHash,
		"role":          user.Role,
	}

	respData, err := r.postgrest.Post("/users", data)
	if err != nil {
		return nil, err
	}

	var createdUser dto.PostgRESTUser
	if err := json.Unmarshal(respData, &createdUser); err != nil {
		return nil, err
	}

	return &createdUser, nil
}

// Update updates a user
func (r *UserRepository) Update(id int, updates map[string]interface{}) (*dto.PostgRESTUser, error) {
	filters := map[string]string{
		"id": fmt.Sprintf("eq.%d", id),
	}

	respData, err := r.postgrest.Patch("/users", filters, updates)
	if err != nil {
		return nil, err
	}

	var updatedUser dto.PostgRESTUser
	if err := json.Unmarshal(respData, &updatedUser); err != nil {
		return nil, err
	}

	return &updatedUser, nil
}

// Delete deletes a user
func (r *UserRepository) Delete(id int) error {
	filters := map[string]string{
		"id": fmt.Sprintf("eq.%d", id),
	}

	return r.postgrest.Delete("/users", filters)
}
