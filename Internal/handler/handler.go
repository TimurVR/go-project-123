package handler

import (
	"context"
	"go-project/Internal/repository"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func App(db *repository.Storage) {
	ctx, cancel := context.WithCancel(context.Background())
	APP := A{
		DB:      db,
		Ctx:     ctx,
		Cancel:  cancel,
		Counter: 1,
	}
	APP.StartBackgroundWorker()
	http.HandleFunc("/link", APP.CreatLinks)
	http.HandleFunc("/see", APP.GetLinks)
	log.Println("Server starting on :8080")
	go func() {
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatal("Server error:", err)
		}
	}()
	APP.WaitForShutdown()
}

func (a *A) StartBackgroundWorker() {
	a.Wg.Add(1)
	go a.backgroundWorker()
}

func (a *A) backgroundWorker() {
	defer a.Wg.Done()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	log.Println("Worker started")

	for {
		select {
		case <-a.Ctx.Done():
			log.Println("Worker stoped")
			return
		case <-ticker.C:
			a.proccesExpiredLinks()
		}
	}
}

func (a *A) proccesExpiredLinks() {
	a.DB.ProcesLinks()
	log.Println("Sucess")
}

func (a *A) WaitForShutdown() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("Shutdown")
	a.Cancel()
	a.Wg.Wait()
	log.Println("Shutdown complete")
}

//post
//get
//stop
//start
//reload
