package config

import (
	"github.com/goravel/framework/facades"
)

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
