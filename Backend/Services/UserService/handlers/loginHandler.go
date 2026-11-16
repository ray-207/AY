package handlers

import(
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"AyBackend/Services/UserService/models"
	"AyBackend/Services/UserService/lib"
)

type LoginHandler struct{
	DB *sql.DB
}

func(h *LoginHandler) Login(w http.ResponseWriter, r *http.Request){
	var req models.LoginRequest

	Error := json.NewDecoder(r.Body).Decode(&req)
	if Error != nil{
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	var hashedPassword string

	err := h.DB.QueryRowContext(r.Context(),
	`SELECT password_hash FROM Users WHERE username = $1`,
	req.Username).Scan(&hashedPassword)
	if errors.Is(err, sql.ErrNoRows){
		http.Error(w, "Username does not exists!", http.StatusBadRequest)
		return
	}
	if err != nil{
		http.Error(w, "something wrong", http.StatusInternalServerError)
	}
	
	var currUser models.LoginResponse
	passwordIsValid := lib.VerifyPassword(req.Password, hashedPassword)

	if(!passwordIsValid){
		http.Error(w, "Wrong password", http.StatusBadRequest)
		return
	}
	
	getDataError := h.DB.QueryRowContext(r.Context(),
	`SELECT first_name, last_name, username, date_of_birth FROM Users WHERE username = $1`,
	req.Username).Scan(&currUser.First_name, &currUser.Last_name, &currUser.Username, &currUser.Date_of_birth, currUser.Last_name)
	if getDataError != nil{
		http.Error(w, "something wrong", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(currUser)
}