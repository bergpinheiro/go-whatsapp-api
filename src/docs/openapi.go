package docs

import _ "embed"

// OpenAPISpec is the embedded REST API specification served at /docs/openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
