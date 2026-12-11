package openapi

import (
	"github.com/goravel/framework/contracts/config"
	"github.com/rusmanplatd/goravel-openapi/commands"
)

type OpenAPI struct {
	config config.Config
}

func NewOpenAPI(config config.Config) *OpenAPI {
	return &OpenAPI{config: config}
}

func (o *OpenAPI) Generate() error {
	return commands.NewGenerateOpenApi(o.config).Generate()
}
