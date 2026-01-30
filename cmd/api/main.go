package main

import (
	_ "github.com/shinnigami911/SocialNetwork/docs"
	"github.com/shinnigami911/SocialNetwork/internal/server"
	"log"
)

//	@title			SocialNetwork API
//	@description	API for SocialNetwork, a social network for general users
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@BasePath					/v1
//
//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						Authorization
//	@description

func main() {
	srv, err := server.NewServer()
	if err != nil {
		log.Panic(err)
		return
	}
	mux := srv.Mount()
	log.Fatal(srv.Run(mux))
}
