package main

import (
	"assignment/domains/url_shortener/entities"
	"assignment/wizards"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	wizards.PostgresDatabase.GetInstance().AutoMigrate(
		&entities.URL_mapping{},
		&entities.URL_click{},
	)

	router := gin.Default()

	wizards.RegisterServer(router)
	router.Run(fmt.Sprintf(":%d", wizards.Config.Server.Port))
}
