package wizards

import (
	"assignment/config"
	"assignment/domains/url_shortener/handlers"
	"assignment/domains/url_shortener/repositories"
	"assignment/domains/url_shortener/usecase"
	"assignment/infrastructure"
)

var (
	Config = config.GetConfig()

	//Storage
	PostgresDatabase = infrastructure.NewPostgresDatabase(Config)

	//repo
	URLShortenerDatabaseRepo = repositories.NewDatabaseUserRepository(PostgresDatabase)

	URLShortenerUc   = usecase.NewURLShortenerUseCase(URLShortenerDatabaseRepo, config.GetConfig().Server.BaseURL)
	URLShortenerHttp = handlers.NewUserHttp(URLShortenerUc)
)
