package repository

import (
	"fmt"
	"net/http"
	"sync"
)

type Link struct {
	Name   string
	Status string
}

type Storage struct {
	Repo  map[int][]Link
	mutex sync.RWMutex
}

func (s *Storage) CreateLink(id int, link Link) {
	mas := s.Repo[id]
	mas = append(mas, link)
	s.Repo[id] = mas
}
func (s *Storage) GetLinks() {
	fmt.Print(s.Repo)
}
func (s *Storage) ProcesLinks() {
	var wg sync.WaitGroup

	for key, values := range s.Repo {
		for index, url := range values {
			if url.Status == "procesing" {
				wg.Add(1)
				go func(key int, index int, url Link) {
					defer wg.Done()

					resp, err := http.Get(url.Name)
					if err != nil {
						url.Status = "not available"
					} else {
						defer resp.Body.Close()
						if resp.StatusCode >= 200 && resp.StatusCode < 300 {
							url.Status = "available"
						} else {
							url.Status = "not available"
						}
					}
					s.mutex.Lock()
					defer s.mutex.Unlock()
					if len(s.Repo[key]) > index {
						s.Repo[key][index] = url
					}
				}(key, index, url)
			}
		}
	}
	wg.Wait()
}
