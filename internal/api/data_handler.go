package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type DataHandler struct{}

func NewDataHandler() *DataHandler {
	return &DataHandler{}
}

func (dh DataHandler) HandleDataById(w http.ResponseWriter, r *http.Request) {
	paramsDataId := chi.URLParam(r, "id")
	if paramsDataId == "" {
		http.NotFound(w, r)
		return
	}

	dataId, err := strconv.ParseInt(paramsDataId, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	fmt.Fprintf(w, "This is the data ID %d\n", dataId)
}

func (dh DataHandler) HandleCreateData(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "You created a data unit \n")
}
