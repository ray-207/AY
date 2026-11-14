package models

type RegisterRequest struct {
	first_name string `json:"first_name"`
	last_name string `json:"last_name"`
	Username string `json:"username"`

}

type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}