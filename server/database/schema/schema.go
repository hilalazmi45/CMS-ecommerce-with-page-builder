// Package schema holds the tables that the Laravel migrations build.
package schema

import _ "embed"

//go:embed mysql.sql
var MySQL string

//go:embed sqlite.sql
var SQLite string
