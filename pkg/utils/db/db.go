// Package db provides database utility functions for connection string generation.
package db

import (
	"fmt"
	"strings"
)

// postgresValueEscaper escapes the characters that are special inside a quoted DSN value.
var postgresValueEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

// GetMySQLDsn creates a MySQL DSN string.
// about DSN document.
// https://github.com/go-sql-driver/mysql#dsn-data-source-name
func GetMySQLDsn(username, password, server, port, db, parameter string) string {
	finalParameter := parameter
	if !strings.HasPrefix(parameter, "?") {
		finalParameter = "?" + parameter
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s%s", username, password, server, port, db, finalParameter)
}

// GetPostgresDsn creates a Postgres keyword/value DSN string.
// Values that are empty or contain a space, a quote, or a backslash are quoted; parameter is appended as is.
// https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-CONNSTRING-KEYWORD-VALUE
func GetPostgresDsn(user, password, host, port, dbname, parameter string) string {
	return fmt.Sprintf("user=%s password=%s host=%s port=%s dbname=%s %s",
		quotePostgresValue(user), quotePostgresValue(password), quotePostgresValue(host), quotePostgresValue(port), quotePostgresValue(dbname), parameter)
}

// quotePostgresValue quotes value when the DSN parser would otherwise misread it.
func quotePostgresValue(value string) string {
	if value != "" && !strings.ContainsAny(value, " \t\r\n\v\f'\\") {
		return value
	}
	return "'" + postgresValueEscaper.Replace(value) + "'"
}
