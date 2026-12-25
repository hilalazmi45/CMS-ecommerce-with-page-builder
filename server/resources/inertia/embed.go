// Package resources embeds the files the Inertia responses are built from.
package resources

import _ "embed"

// Routes is the named-route contract shared with route() in the frontend.
//
//go:embed routes.json
var Routes []byte

// ZiggyScript is route.umd.js from tightenco/ziggy 2.6.3 (MIT, Tighten Co).
//
//go:embed ziggy.umd.js
var ZiggyScript string

//go:embed app.html
var AppTemplate string
