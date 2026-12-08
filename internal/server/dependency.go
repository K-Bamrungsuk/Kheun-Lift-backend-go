package server

import (
	"log"

	weightclasshandler "kheun-Lift-backend-go/internal/api/http/handler/weightclass"
	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/api/http/route"
	"kheun-Lift-backend-go/internal/config"
	weightclassrepository "kheun-Lift-backend-go/internal/infra/db/repository/weightclass"
	weightclassusecase "kheun-Lift-backend-go/internal/usecase/weightclass"
	userrepository "kheun-Lift-backend-go/internal/user/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

type dependency struct {
	sessionCookie     middleware.SessionCookie
	profileImageStore *userrepository.ProfileImageStore
	handlers          route.Handlers
}

func newDependency(appConfig config.Config, pool *pgxpool.Pool) dependency {
	if appConfig.R2.Bucket == "" {
		log.Println("R2_BUCKET is not set: profile image upload and delete will fail")
	}
	weightClassRepository := weightclassrepository.New(pool)
	weightClassUsecase := weightclassusecase.New(weightClassRepository)
	weightClassHandler := weightclasshandler.New(weightClassUsecase)
	return dependency{
		sessionCookie: middleware.SessionCookie{
			Secure: appConfig.CookieSecure,
			Domain: appConfig.CookieDomain,
		},
		profileImageStore: userrepository.NewProfileImageStore(
			appConfig.R2.AccountID,
			appConfig.R2.AccessKeyID,
			appConfig.R2.SecretAccessKey,
			appConfig.R2.Bucket,
			appConfig.R2.PublicURL,
		),
		handlers: route.Handlers{
			WeightClass: weightClassHandler,
		},
	}
}
