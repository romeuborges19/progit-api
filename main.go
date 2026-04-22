package main

import (
	_ "main/docs"
	"main/internal/db"
	"main/server"
)

// @title           Periodization API
// @version         1.0
// @description     Swagger for my periodization app

// @host      localhost:8082

// @securityDefinitions.basic  BasicAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	conn := db.GetConn()
	s := server.NewServer(":8082", conn)
	s.Setup()
}
