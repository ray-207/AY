package models

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"` 
}

type LoginResponse struct {
	First_name string `json:"first_name"`
	Last_name string `json:"last_name"`
	Username string `json:"username"`
	Date_of_birth string `json:"date_of_birth"`
}