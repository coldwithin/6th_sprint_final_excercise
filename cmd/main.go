package main

import (
	"fmt"
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := &log.Logger{}
	srv := server.NewServer(logger)
	err := srv.Srv.ListenAndServe()
	if err != nil {
		fmt.Println(err)
		srv.Log.Fatal(err)
	}
}
