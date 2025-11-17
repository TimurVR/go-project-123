package main

import (
	"go-project/Internal/handler"
	"go-project/Internal/repository"
)

func main() {
	DB := repository.Storage{Repo: make(map[int][]repository.Link)}
	handler.App(&DB)

}
