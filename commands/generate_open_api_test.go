package commands

import (
	"go/ast"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTestGoFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestFindModuleExampleDirs(t *testing.T) {
	t.Run("discovers single-level and nested module request and response example dirs", func(t *testing.T) {
		root := t.TempDir()
		modulesRoot := filepath.Join(root, "modules")

		expectedReqDirs := []string{
			filepath.Join(modulesRoot, "geo", "http", "requests", "examples"),
			filepath.Join(modulesRoot, "platform", "billing", "http", "requests", "examples"),
		}
		expectedRespDirs := []string{
			filepath.Join(modulesRoot, "geo", "http", "responses", "examples"),
			filepath.Join(modulesRoot, "platform", "billing", "http", "responses", "examples"),
		}
		ignoredDirs := []string{
			filepath.Join(modulesRoot, "geo", "http", "controllers", "examples"),
			filepath.Join(modulesRoot, "geo", "examples"),
			filepath.Join(modulesRoot, "vendor", "thirdparty", "http", "requests", "examples"),
			filepath.Join(modulesRoot, "node_modules", "pkg", "http", "responses", "examples"),
		}

		for _, dir := range append(append(expectedReqDirs, expectedRespDirs...), ignoredDirs...) {
			require.NoError(t, os.MkdirAll(dir, 0o755))
		}

		reqDirs, respDirs := findModuleExampleDirs(modulesRoot)
		assert.Equal(t, expectedReqDirs, reqDirs)
		assert.Equal(t, expectedRespDirs, respDirs)
	})

	t.Run("returns empty slices when modules directory does not exist", func(t *testing.T) {
		reqDirs, respDirs := findModuleExampleDirs(filepath.Join(t.TempDir(), "nonexistent"))
		assert.Empty(t, reqDirs)
		assert.Empty(t, respDirs)
	})
}

func TestLoadExampleMaps(t *testing.T) {
	root := t.TempDir()
	appRoot := filepath.Join(root, "app")
	modulesRoot := filepath.Join(root, "modules")

	writeTestGoFile(t, filepath.Join(appRoot, "http", "requests", "examples", "auth.go"), `package examples

var ExampleAppLogin = map[string]any{
	"email": "user@example.com",
}
`)
	writeTestGoFile(t, filepath.Join(appRoot, "http", "responses", "examples", "auth.go"), `package examples

var ExampleAppLoginResponse = map[string]any{
	"status": "ok",
}
`)
	writeTestGoFile(t, filepath.Join(modulesRoot, "geo", "http", "requests", "examples", "city.go"), `package examples

var ExampleCreateCityFull = map[string]any{
	"name": "Bandung",
	"code": "BDG",
}
`)
	writeTestGoFile(t, filepath.Join(modulesRoot, "geo", "http", "responses", "examples", "city.go"), `package examples

var ExampleCityCreated = map[string]any{
	"id":   "city-1",
	"name": "Bandung",
}
`)
	writeTestGoFile(t, filepath.Join(modulesRoot, "platform", "billing", "http", "requests", "examples", "invoice.go"), `package examples

var ExampleCreateInvoice = map[string]any{
	"amount": 1000,
}
`)
	writeTestGoFile(t, filepath.Join(modulesRoot, "platform", "billing", "http", "responses", "examples", "invoice.go"), `package examples

var ExampleInvoiceCreated = map[string]any{
	"invoice_no": "INV-001",
}
`)

	loaded := loadExampleMaps(appRoot, modulesRoot)

	prevGlobal := globalExampleMap
	globalExampleMap = loaded
	t.Cleanup(func() { globalExampleMap = prevGlobal })

	emptyFile := &ast.File{}

	tests := []struct {
		name     string
		varName  string
		expected map[string]any
	}{
		{
			name:     "app request example",
			varName:  "ExampleAppLogin",
			expected: map[string]any{"email": "user@example.com"},
		},
		{
			name:     "app response example",
			varName:  "ExampleAppLoginResponse",
			expected: map[string]any{"status": "ok"},
		},
		{
			name:     "module request example",
			varName:  "ExampleCreateCityFull",
			expected: map[string]any{"name": "Bandung", "code": "BDG"},
		},
		{
			name:     "module request example qualified",
			varName:  "examples.ExampleCreateCityFull",
			expected: map[string]any{"name": "Bandung", "code": "BDG"},
		},
		{
			name:     "module response example",
			varName:  "ExampleCityCreated",
			expected: map[string]any{"id": "city-1", "name": "Bandung"},
		},
		{
			name:     "nested module request example",
			varName:  "ExampleCreateInvoice",
			expected: map[string]any{"amount": int64(1000)},
		},
		{
			name:     "nested module response example",
			varName:  "ExampleInvoiceCreated",
			expected: map[string]any{"invoice_no": "INV-001"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val := resolveExampleValue(emptyFile, tt.varName)
			assert.Equal(t, tt.expected, val)
		})
	}
}
