// Package mail holds the layout of transactional emails.
package mail

import _ "embed"

//go:embed message.gohtml
var Template string
