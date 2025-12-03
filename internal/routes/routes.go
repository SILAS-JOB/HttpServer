package routes

import (
	"HttpServer/internal/app"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", app.HealthCheck)
	r.Get("/data/{id}", app.DataHandler.HandleDataById)

	r.Post("/data", app.DataHandler.HandleCreateData)

	return r
}
