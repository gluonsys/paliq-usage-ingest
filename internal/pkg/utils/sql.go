package utils

import "database/sql"

func GetNullableStringValue(s sql.NullString) string {
	if s.Valid {
		return s.String
	} else {
		return ""
	}
}
