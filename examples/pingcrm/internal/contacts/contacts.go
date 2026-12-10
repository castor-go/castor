package contacts

import (
	"net/http"

	"github.com/castor-go/castor"
)

func ContactsRoutes() castor.RouteGroup {
	return castor.Group("/contacts",
		castor.Get("/", func(res http.ResponseWriter, req *http.Request) {
			res.Write([]byte("Login"))
		}),
		castor.Get("/new", func(res http.ResponseWriter, req *http.Request) {
			res.Write([]byte("Login"))
		}),
		castor.Get("/{id}/edit", func(res http.ResponseWriter, req *http.Request) {

		}),
	)
}
