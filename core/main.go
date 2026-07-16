package main

import (

	// "github.com/cxrtisxl/souls/core/server"

	"github.com/cxrtisxl/souls/core/server"
	"github.com/cxrtisxl/souls/core/services"

	// "github.com/cxrtisxl/souls/core/tools"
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

	// id, err := entities.TryNewUser("hello@world.com")
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// fmt.Println(id)

	// services.InitOpenRouter()
	// resp, err := tools.Embed("Hello world")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(resp)

	server.Run()
}
