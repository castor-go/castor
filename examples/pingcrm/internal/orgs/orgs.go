package orgs

import (
	"net/http"

	"github.com/castor-go/castor"
)

func OrgsRoutes() castor.RouteGroup {
	return castor.Group("/orgs",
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
