package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func DataHandler(w http.ResponseWriter, r *http.Request) {
	table := strings.TrimPrefix(r.URL.Path, "/data/")
	w.Header().Set("Content-Type", "application/json")

	roleID := r.Header.Get("X-ROLE-ID")
	isAdmin := r.Header.Get("X-IS-ADMIN") == "true"

	if table == "" {
		http.Error(w, "Table required", http.StatusBadRequest)
		return
	}

	// ADMIN 
	if isAdmin {
		rows, err := DB.Query("SELECT * FROM " + table)
		if err != nil {
			http.Error(w, "Query error", 500)
			return
		}
		sendRows(w, rows)
		return
	}

	
	perms, err := GetRolePermissions(parseInt(roleID))
	if err != nil {
		http.Error(w, "Permission error", 500)
		return
	}

	tablePermRaw, exists := perms[table]
	if !exists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	tablePerm := tablePermRaw.(map[string]interface{})
	tableAccess := tablePerm["table"].(map[string]interface{})

	if tableAccess["view"] != true {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	fields := tablePerm["fields"].(map[string]interface{})
	allowed := []string{"id"}

	for field, rule := range fields {
		r := rule.(map[string]interface{})
		if r["view"] == true {
			allowed = append(allowed, field)
		}
	}

	query := fmt.Sprintf(
		"SELECT %s FROM %s",
		strings.Join(allowed, ","),
		table,
	)

	rows, err := DB.Query(query)
	if err != nil {
		http.Error(w, "Query error", 500)
		return
	}

	sendRows(w, rows)
}

func sendRows(w http.ResponseWriter, rows *sql.Rows) {
	defer rows.Close()

	cols, _ := rows.Columns()
	result := []map[string]interface{}{}

	for rows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))

		for i := range values {
			ptrs[i] = &values[i]
		}

		rows.Scan(ptrs...)

		row := map[string]interface{}{}
		for i, col := range cols {
			if b, ok := values[i].([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = values[i]
			}
		}
		result = append(result, row)
	}

	json.NewEncoder(w).Encode(result)
}

func parseInt(s string) int64 {
	var i int64
	fmt.Sscan(s, &i)
	return i
}