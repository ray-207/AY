package handlers

import(
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"AyBackend/Services/UserService/models"
	"AyBackend/Services/UserService/lib"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserHandler struct {
	DB *sql.DB
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest

	Error := json.NewDecoder(r.Body).Decode(&req)
	if Error != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	
	HashedPassword, hashPwErr := lib.HashPassword(req.Password)
	if hashPwErr != nil{
		http.Error(w, "internal server error!", http.StatusInternalServerError)
		return
	}
	HashedPersonalAnswer, HashPaErr := lib.HashPassword(req.Personal_security_answer)
	if HashPaErr != nil{
		http.Error(w, "internal server error!", http.StatusInternalServerError)
		return
	}	

	var user models.UserResponse

	err := h.DB.QueryRowContext(
		r.Context(),
		`INSERT INTO Users (first_name, last_name, username, password_hash, email, date_of_birth, personal_security_answer_hash, personal_security_answer_type)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING user_id, username`,
		req.First_name, req.Last_name, req.Username,
		HashedPassword, req.Email, req.Date_of_birth, HashedPersonalAnswer, req.Personal_security_answer_type,
	).Scan(
		&user.ID,
		&user.Username,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "username already exists", http.StatusConflict)
			return
		}

		log.Println("Error: ", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}