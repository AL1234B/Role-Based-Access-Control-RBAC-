package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var req LoginRequest
	json.NewDecoder(r.Body).Decode(&req)

	row := DB.QueryRow(
		"SELECT id, role_id, is_admin FROM users WHERE username=? AND password=?",
		req.Username, req.Password,
	)

	var userID int
	var roleID sql.NullInt64
	var isAdmin bool

	err := row.Scan(&userID, &roleID, &isAdmin)
	if err != nil {
		http.Error(w, "Invalid login", 401)
		return
	}

	resp := map[string]interface{}{
		"user_id":  userID,
		"role_id":  roleID.Int64,
		"is_admin": isAdmin,
	}

	json.NewEncoder(w).Encode(resp)
}