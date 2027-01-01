package server

import (
	"log"

	achievementhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/achievement"
	authhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/auth"
	exercisehandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/exercise"
	leaderboardhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/leaderboard"
	lifthandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/lift"
	userhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/user"
	weightclasshandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/weightclass"
	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/api/http/route"
	"kheun-Lift-backend-go/services/api/internal/config"
	"kheun-Lift-backend-go/services/api/internal/infra/aiverifier"
	"kheun-Lift-backend-go/services/api/internal/infra/db"
	achievementrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/achievement"
	exerciserepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/exercise"
	leaderboardrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/leaderboard"
	liftrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/lift"
	liftvideocheckrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/liftvideocheck"
	passwordresetrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/passwordreset"
	registrationrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/registration"
	sessionrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/session"
	userrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/user"
	weightclassrepository "kheun-Lift-backend-go/services/api/internal/infra/db/repository/weightclass"
	"kheun-Lift-backend-go/services/api/internal/infra/email"
	"kheun-Lift-backend-go/services/api/internal/infra/r2"
	achievementusecase "kheun-Lift-backend-go/services/api/internal/usecase/achievement"
	authusecase "kheun-Lift-backend-go/services/api/internal/usecase/auth"
	exerciseusecase "kheun-Lift-backend-go/services/api/internal/usecase/exercise"
	leaderboardusecase "kheun-Lift-backend-go/services/api/internal/usecase/leaderboard"
	liftusecase "kheun-Lift-backend-go/services/api/internal/usecase/lift"
	liftvideocheckusecase "kheun-Lift-backend-go/services/api/internal/usecase/liftvideocheck"
	userusecase "kheun-Lift-backend-go/services/api/internal/usecase/user"
	weightclassusecase "kheun-Lift-backend-go/services/api/internal/usecase/weightclass"
	"kheun-Lift-backend-go/services/api/internal/worker"

	"github.com/jackc/pgx/v5/pgxpool"
)

type dependency struct {
	sessionFinder middleware.SessionFinder
	handlers      route.Handlers
	// nil when AI_VERIFIER_URL is empty
	liftVideoCheckWorker *worker.LiftVideoCheckWorker
}

func newDependency(appConfig config.Config, pool *pgxpool.Pool) dependency {
	if appConfig.R2.Bucket == "" {
		log.Println("R2_BUCKET is not set: profile image upload and delete will fail")
	}
	if appConfig.ResendAPIKey == "" || appConfig.EmailFrom == "" {
		log.Println("RESEND_API_KEY or EMAIL_FROM is not set: sign-up and password reset emails will not be sent")
	}
	// Shared: used by more than one feature
	transactor := db.NewTransactor(pool)
	userRepository := userrepository.New(pool)
	exerciseRepository := exerciserepository.New(pool)
	weightClassRepository := weightclassrepository.New(pool)
	sessionCookie := middleware.SessionCookie{
		Secure: appConfig.CookieSecure,
		Domain: appConfig.CookieDomain,
	}

	// Exercise
	exerciseUsecase := exerciseusecase.New(exerciseRepository)
	exerciseHandler := exercisehandler.New(exerciseUsecase)

	// Weight class
	weightClassUsecase := weightclassusecase.New(weightClassRepository)
	weightClassHandler := weightclasshandler.New(weightClassUsecase)

	// Achievement
	achievementRepository := achievementrepository.New(pool)
	achievementUsecase := achievementusecase.New(achievementRepository)
	achievementHandler := achievementhandler.New(achievementUsecase)

	// Lift
	liftRepository := liftrepository.New(pool)
	liftVideoCheckRepository := liftvideocheckrepository.New(pool)
	var liftVideoCheckWorker *worker.LiftVideoCheckWorker
	var wakeVideoCheck func()
	if appConfig.AIVerifier.URL == "" {
		log.Println("AI_VERIFIER_URL is not set: lift videos will not be checked")
	} else {
		videoChecker := aiverifier.New(appConfig.AIVerifier.URL, appConfig.AIVerifier.Token)
		liftVideoCheckUsecase := liftvideocheckusecase.New(transactor, liftRepository, liftVideoCheckRepository, videoChecker, appConfig.AIVerifier.AutoReject)
		liftVideoCheckWorker = worker.NewLiftVideoCheckWorker(liftVideoCheckUsecase)
		wakeVideoCheck = liftVideoCheckWorker.Wake
	}
	liftUsecase := liftusecase.New(transactor, liftRepository, userRepository, exerciseRepository, weightClassRepository, liftVideoCheckRepository, achievementRepository, wakeVideoCheck)
	liftHandler := lifthandler.New(liftUsecase)

	// Leaderboard
	leaderboardRepository := leaderboardrepository.New(pool)
	leaderboardUsecase := leaderboardusecase.New(leaderboardRepository, weightClassRepository)
	leaderboardHandler := leaderboardhandler.New(leaderboardUsecase)

	// Auth
	sessionRepository := sessionrepository.New(pool)
	registrationRepository := registrationrepository.New(pool)
	passwordResetRepository := passwordresetrepository.New(pool)
	resendMailer := email.NewResendMailer(appConfig.ResendAPIKey, appConfig.EmailFrom)
	authUsecase := authusecase.New(transactor, userRepository, sessionRepository, registrationRepository, passwordResetRepository, resendMailer)
	authHandler := authhandler.New(authUsecase, sessionCookie)

	// User
	profileImageStore := r2.NewProfileImageStore(
		appConfig.R2.AccountID,
		appConfig.R2.AccessKeyID,
		appConfig.R2.SecretAccessKey,
		appConfig.R2.Bucket,
		appConfig.R2.PublicURL,
		appConfig.R2.KeySecret,
	)
	userUsecase := userusecase.New(transactor, userRepository, liftRepository, weightClassRepository, profileImageStore)
	userHandler := userhandler.New(userUsecase, sessionCookie)
	return dependency{
		sessionFinder:        authUsecase,
		liftVideoCheckWorker: liftVideoCheckWorker,
		handlers: route.Handlers{
			Achievement: achievementHandler,
			Auth:        authHandler,
			Exercise:    exerciseHandler,
			Leaderboard: leaderboardHandler,
			Lift:        liftHandler,
			User:        userHandler,
			WeightClass: weightClassHandler,
		},
	}
}
