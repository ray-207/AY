package handlers

import(
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"AyBackend/Services/UserService/models"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserHandler struct {
	DB *sql.DB
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.Username = strings.TrimSpace(req.Username)

	if req.Username == "" || len(req.Username) > 100 {
		http.Error(w, "invalid username", http.StatusBadRequest)
		return
	}
	
	var user models.UserResponse

	err := h.DB.QueryRowContext(
		r.Context(),
		`INSERT INTO Users (first_name, last_name, username, password_hash, email, date_of_birth, personal_security_answer_hash, personal_security_answer_type)
		VALUES ($1)
		RETURNING user_id, username`,
		req.Username,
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