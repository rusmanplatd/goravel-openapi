package main

import (
	"os"

	"github.com/goravel/framework/packages"
	"github.com/goravel/framework/packages/modify"
	"github.com/goravel/framework/support/file"
	"github.com/goravel/framework/support/path"
)

func main() {
	setup := packages.Setup(os.Args)
	module := setup.Paths().Module().String()

	config, err := file.GetPackageContent(module, "setup/config/openapi.go")
	if err != nil {
		panic(err)
	}

	openapiHTML, err := file.GetPackageContent(module, "setup/public/docs/openapi.html")
	if err != nil {
		panic(err)
	}

	scalarHTML, err := file.GetPackageContent(module, "setup/public/docs/scalar.html")
	if err != nil {
		panic(err)
	}

	serviceProvider := "&openapi.ServiceProvider{}"
	moduleImport := setup.Paths().Module().Import()

	setup.Install(
		// Add the service provider to the providers slice in bootstrap/providers.go
		modify.RegisterProvider(moduleImport, serviceProvider),

		// Add the config file to the config directory
		modify.File(path.Config("openapi.go")).Overwrite(config),

		// Add Swagger UI and Scalar HTML viewers to public/docs
		modify.File(path.Public("docs", "openapi.html")).Overwrite(openapiHTML),
		modify.File(path.Public("docs", "scalar.html")).Overwrite(scalarHTML),
	).Uninstall(
		// Remove Swagger UI and Scalar HTML viewers from public/docs
		modify.File(path.Public("docs", "scalar.html")).Remove(),
		modify.File(path.Public("docs", "openapi.html")).Remove(),

		// Remove the config file from the config directory
		modify.File(path.Config("openapi.go")).Remove(),

		// Remove the service provider from the providers slice in bootstrap/providers.go
		modify.UnregisterProvider(moduleImport, serviceProvider),
	).Execute()
}
