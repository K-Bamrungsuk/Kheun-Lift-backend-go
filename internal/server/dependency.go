package server

import (
	"log"

	"kheun-Lift-backend-go/internal/api/http/middleware"
	"kheun-Lift-backend-go/internal/config"
	userrepository "kheun-Lift-backend-go/internal/user/repository"
)

type dependency struct {
	sessionCookie     middleware.SessionCookie
	profileImageStore *userrepository.ProfileImageStore
}

func newDependency(appConfig config.Config) dependency {
	if appConfig.R2.Bucket == "" {
		log.Println("R2_BUCKET is not set: profile image upload and delete will fail")
	}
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
	}
}
