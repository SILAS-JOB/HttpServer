package app

import (
	"HttpServer/internal/api"
	"HttpServer/internal/store"
	"HttpServer/migrations"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
)

type Application struct {
	Logger      *log.Logger
	DataHandler *api.DataHandler
	DB          *sql.DB
}

func NewApplication() (*Application, error) {
	pgDB, err := store.Open()
	if err != nil {
		return nil, err
	}

	err = store.MigrateFS(pgDB, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	dataHandler := api.NewDataHandler()

	app := &Application{
		Logger:      logger,
		DataHandler: dataHandler,
		DB:          pgDB,
	}

	return app, nil
}

func (a Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Status available \n")
}
