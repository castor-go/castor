package auth

import (
	"net/http"

	"github.com/castor-go/castor"
	"github.com/castor-go/pingcrm/internal/auth/views"
	"github.com/castor-go/pingcrm/internal/shared/datastar"
)

type LoginFormData struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func AuthRoutes() castor.RouteGroup {
	return castor.Group("/auth",
		castor.Get("/login", func(res http.ResponseWriter, req *http.Request) {
			loginView := views.LoginPage()
			loginView.Render(req.Context(), res)
		}),
		castor.Post("/login", func(res http.ResponseWriter, req *http.Request) {
			var data LoginFormData
			log := castor.GetLog(req)

			if err := datastar.ReadSignals(req, &data); err != nil {
				http.Error(res, "fail to read signals", http.StatusNoContent)
				return
			}

			sse := castor.SSE(res)

			if data.Email != "admin@pingcrm.com" {
				notif := datastar.NewComponent(`<div id="notification" class="mb-4 text-center text-sm font-medium text-amber-600"><p>Invalid credentials</p></div>`)
				datastar.PatchElement(sse, notif)
				return
			}

			log.Info("Data Submitted", "email", data.Email)
			datastar.Redirect(sse, "/dashboard")
			sse.Close()
		}),
		castor.Get("/logout", func(res http.ResponseWriter, req *http.Request) {
			castor.Redirect(res, "/auth/login")
		}),
	)
}
