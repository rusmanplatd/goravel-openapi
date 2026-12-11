# Goravel OpenAPI

[![CI](https://github.com/rusmanplatd/goravel-openapi/actions/workflows/ci.yml/badge.svg)](https://github.com/rusmanplatd/goravel-openapi/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/rusmanplatd/goravel-openapi.svg)](https://pkg.go.dev/github.com/rusmanplatd/goravel-openapi)
[![Docs](https://img.shields.io/badge/docs-GitHub%20Pages-0969da)](https://rusmanplatd.github.io/goravel-openapi/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Goravel OpenAPI** is a static-analysis OpenAPI 3.0.3 specification generator for [Goravel](https://www.goravel.dev/). It parses your Goravel routes, controller annotations, models, request validation rules, response structs, and Go example variables via Go's AST to generate validated `openapi.yaml` and `openapi.json` documents.

📖 **Documentation:** [https://rusmanplatd.github.io/goravel-openapi/](https://rusmanplatd.github.io/goravel-openapi/)

## Features

- **Zero-runtime AST generation**: Scans `routes/`, `app/http/controllers/`, `app/models/`, `app/http/requests/`, and `app/http/responses/` directly from Go source
- **Dual YAML & JSON output + interactive viewers**: Generates structurally validated OpenAPI 3.0.3 specs to `public/docs/openapi.yaml` and `public/docs/openapi.json`, and publishes ready-to-use Swagger UI (`public/docs/openapi.html`) and Scalar (`public/docs/scalar.html`) viewers
- **Rich controller annotations**: Supports `@Summary`, `@Description`, `@Tags`, `@TagDescription`, `@Param`, `@Success`, `@Failure`, `@Router`, `@Accept`/`@Consumes`, `@Produce`, `@Security`, `@Public`, `@Deprecated`, and `@ID`
- **Schema composition**: Supports `{oneOf}`, `{anyOf}`, `{allOf}`, pipe-separated types (`responses.A|responses.B`), and automatic merging of multiple response lines per status code
- **Paired scenarios & Go examples**: Link Go `var`/`const` payloads from `app/` and `modules/**/http/{requests,responses}/examples` using `@Scenario`, `@RequestExample`, and `@ResponseExample`
- **Validation rule extraction**: Reads Goravel `Rules()` methods (`required`, `min:`, `max:`, `min_len:`, `max_len:`, `email`, `uuid`, `date`, `date_time`, `numeric`, `integer`, `in:`, and `.*.` nested arrays) plus `binding:` tags into OpenAPI schema constraints
- **Built-in security schemes**: Pre-configures `BearerAuth` (JWT), `apiKey` (`X-API-Key`), `oauth2`, and `basicAuth`
- **Artisan command & Go facade**: Run `go run . artisan openapi:generate` or invoke `facades.OpenAPI().Generate()` programmatically

## Installation

Install the package using Goravel's package installer:

```bash
go run . artisan package:install github.com/rusmanplatd/goravel-openapi
```

This registers `&openapi.ServiceProvider{}` in `bootstrap/providers.go` and publishes:
- `config/openapi.go`
- `public/docs/openapi.html` (Swagger UI)
- `public/docs/scalar.html` (Scalar API Reference)

Serve the `public/docs` directory from your Goravel routes (for example, `facades.Route().Static("/api/docs", "./public/docs")`) to view your API docs at `/api/docs/openapi.html` or `/api/docs/scalar.html`.

## Usage

### Generate OpenAPI Documentation

Run the Artisan command from your Goravel project root:

```bash
go run . artisan openapi:generate
```

By default, this generates:
- `public/docs/openapi.yaml`
- `public/docs/openapi.json`

### Programmatic Usage

Trigger generation directly from Go code using the facade:

```go
import "github.com/rusmanplatd/goravel-openapi/facades"

if err := facades.OpenAPI().Generate(); err != nil {
    return err
}
```

### Annotating Controllers

Document your controller methods with doc-comment annotations:

```go
// Store creates a new project.
// @Summary Create project
// @Description Creates a new project inside the active organization.
// @Tags Projects
// @TagDescription Project management endpoints
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body requests.CreateProjectRequest true "Project payload"
// @Scenario full_payload "Full project creation" CreateProjectFullReq 201 CreateProjectFullResp
// @Success 201 {object} responses.ProjectResponse "Project created"
// @Failure 422 {object} responses.ValidationErrorResponse "Validation failed"
// @Router /api/v1/projects [post]
func (c *ProjectController) Store(ctx http.Context) http.Response {
    // ...
}
```

## Configuration (`config/openapi.go`)

```go
package config

import "github.com/goravel/framework/facades"

func init() {
	config := facades.Config()
	config.Add("openapi", map[string]any{
		"title":       "Goravel API",
		"description": "Multi-organization API with role-based access control and activity logging",
		"version":     "1.0.0",
		"contact": map[string]any{
			"name":  "Goravel Team",
			"email": "support@goravel.com",
			"url":   "https://goravel.com",
		},
		"production_url": "https://api.goravel.com",
		"output_yaml":    "public/docs/openapi.yaml",
		"output_json":    "public/docs/openapi.json",
	})
}
```

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) and our [Code of Conduct](CODE_OF_CONDUCT.md) before submitting a pull request.

## Security

If you discover a security vulnerability, please follow the instructions in [SECURITY.md](SECURITY.md).

## License

MIT — see [LICENSE](LICENSE) for details.
