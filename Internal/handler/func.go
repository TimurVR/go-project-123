package handler

import (
	"context"
	"encoding/json"
	"go-project/Internal/repository"
	"log"
	"net/http"
	"sync"
)

type A struct {
	DB      *repository.Storage
	Counter int
	Wg      sync.WaitGroup
	Ctx     context.Context
	Cancel  context.CancelFunc
}

func (a A) CreatLinks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		URLs []string `json:"urls"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Print(err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	for _, val := range request.URLs {
		link := repository.Link{}
		link.Status = "procesing"
		link.Name = val
		a.DB.CreateLink(a.Counter, link)
	}
	a.Counter++

}
func (a A) GetLinks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	a.DB.GetLinks()
}
