package main

import (
	"github.com/cxrtisxl/souls/core/server"
	"github.com/cxrtisxl/souls/core/services"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	err = services.InitDB()
	if err != nil {
		panic(err)
	}

	type Test struct {
		Foo string
	}

	server.Run()
}
