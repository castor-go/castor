package main

import (
	"log"

	"github.com/castor-go/castor"
	"github.com/castor-go/castor/middleware"
	"github.com/castor-go/pingcrm/internal/auth"
	"github.com/castor-go/pingcrm/internal/contacts"
	"github.com/castor-go/pingcrm/internal/dashboard"
	"github.com/castor-go/pingcrm/internal/orgs"
)

func main() {
	server := castor.Server().
		StaticAssets("/assets/**", "./public").
		Middlewares(middleware.Recoverer, middleware.StripSlashes).
		Groups(auth.AuthRoutes(), orgs.OrgsRoutes(), contacts.ContactsRoutes()).
		Routes(castor.Get("/dashboard", dashboard.DashboardHandler))

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
