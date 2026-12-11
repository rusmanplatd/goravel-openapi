package openapi

import (
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/foundation"

	"github.com/rusmanplatd/goravel-openapi/commands"
)

const Binding = "openapi"

var App foundation.Application

type ServiceProvider struct{}

func (receiver *ServiceProvider) Register(app foundation.Application) {
	App = app

	app.Bind(Binding, func(app foundation.Application) (any, error) {
		return NewOpenAPI(app.MakeConfig()), nil
	})
}

func (receiver *ServiceProvider) Boot(app foundation.Application) {
	app.Publishes("github.com/rusmanplatd/goravel-openapi", map[string]string{
		"setup/config/openapi.go":        app.ConfigPath("openapi.go"),
		"setup/public/docs/openapi.html": app.PublicPath("docs/openapi.html"),
		"setup/public/docs/scalar.html":  app.PublicPath("docs/scalar.html"),
	})

	app.Commands([]console.Command{
		commands.NewGenerateOpenApi(app.MakeConfig()),
	})
}
