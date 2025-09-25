package main

import (
	"log"
	"reserve_backend/common/utils"
	"reserve_backend/router"
)

func main() {
	env, err := utils.LoadEnv()
	if err != nil {
		log.Fatal(err)
		return
	}

	dbHost := env.Database.Host
	dbName := env.Database.Name
	dbOption := env.Database.Option

	err = utils.ConnectDatabase(dbHost, dbName, dbOption)
	if err != nil {
		log.Fatal(err)
	}
	defer utils.DisconnectDatabase()

	router.StartRouter()
}
