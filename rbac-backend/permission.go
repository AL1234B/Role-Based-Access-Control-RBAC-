package main

import (
	"database/sql"
	"encoding/json"
)

func GetRolePermissions(roleID int64) (map[string]interface{}, error) {
	row := DB.QueryRow(
		"SELECT config FROM role_permissions WHERE role_id = ?",
		roleID,
	)

	var raw sql.NullString
	err := row.Scan(&raw)
	if err != nil || !raw.Valid {
		return map[string]interface{}{}, nil
	}

	var config map[string]interface{}
	json.Unmarshal([]byte(raw.String), &config)

	return config, nil
}