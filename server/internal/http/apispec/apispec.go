// Package apispec embeds a copy of api/openapi.yaml; `make gen` refreshes it.
package apispec

import _ "embed"

//go:embed openapi.yaml
var Document []byte
