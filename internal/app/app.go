package app

import (
	"HttpServer/internal/api"
	"fmt"
	"log"
	"net/http"
	"os"
)

type Application struct {
	Logger      *log.Logger
	DataHandler *api.DataHandler
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	dataHandler := api.NewDataHandler()

	app := &Application{
		Logger:      logger,
		DataHandler: dataHandler,
	}

	return app, nil
}

func (a Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Status available \n")
}

