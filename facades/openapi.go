package facades

import (
	"log"

	openapi "github.com/rusmanplatd/goravel-openapi"
	"github.com/rusmanplatd/goravel-openapi/contracts"
)

func OpenAPI() contracts.OpenAPI {
	instance, err := openapi.App.Make(openapi.Binding)
	if err != nil {
		log.Println(err)
		return nil
	}

	return instance.(contracts.OpenAPI)
}
