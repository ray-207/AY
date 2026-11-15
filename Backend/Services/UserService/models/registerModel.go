package models

type RegisterRequest struct {
	First_name string `json:"first_name"`
	Last_name string `json:"last_name"`
	Username string `json:"username"`
	Password string `json:"password"`
	Email string `json:"email"`
	Date_of_birth string `json:"date_of_birth"`
	Personal_security_answer string `json:"personal_security_answer"`
	Personal_security_answer_type int `json:"personal_security_answer_type"`
}

type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}