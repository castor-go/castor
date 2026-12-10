package dashboard

import "net/http"

func DashboardHandler(res http.ResponseWriter, req *http.Request) {
	DashboardPage().Render(req.Context(), res)
}
