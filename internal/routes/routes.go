package routes

import (
	"log"
	"net/http"
	"os"

	authhandler "kheun-Lift-backend-go/internal/auth/handler"
	exerciseshandler "kheun-Lift-backend-go/internal/exercises/handler"
	leaderboardshandler "kheun-Lift-backend-go/internal/leaderboards/handler"
	liftshandler "kheun-Lift-backend-go/internal/lifts/handler"
	appmiddleware "kheun-Lift-backend-go/internal/middleware"
	userhandler "kheun-Lift-backend-go/internal/user/handler"
	userrepository "kheun-Lift-backend-go/internal/user/repository"
	weightclasseshandler "kheun-Lift-backend-go/internal/weightclasses/handler"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Setup(router *gin.Engine, pool *pgxpool.Pool) {
	// Env is read once here; handlers receive values.
	appOrigin := os.Getenv("APP_ORIGIN")
	if appOrigin == "" {
		log.Fatal("APP_ORIGIN is required, e.g. http://localhost:3002")
	}
	if os.Getenv("R2_BUCKET") == "" {
		log.Println("R2_BUCKET is not set: profile image upload and delete will fail")
	}
	cookie := appmiddleware.SessionCookie{
		Secure: os.Getenv("COOKIE_SECURE") != "false",
		Domain: os.Getenv("COOKIE_DOMAIN"),
	}
	profileImages := userrepository.NewProfileImageStore(
		os.Getenv("R2_ACCOUNT_ID"),
		os.Getenv("R2_ACCESS_KEY_ID"),
		os.Getenv("R2_SECRET_ACCESS_KEY"),
		os.Getenv("R2_BUCKET"),
		os.Getenv("R2_PUBLIC_URL"),
	)

	// CORS must be registered before any route so preflight (OPTIONS) requests are answered.
	router.Use(appmiddleware.CORS(appOrigin))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Public authentication
	authRateLimit := appmiddleware.RateLimit()
	router.POST("/auth/register", authRateLimit, authhandler.NewRegisterHandler(pool))
	router.POST("/auth/login", authRateLimit, authhandler.NewLoginHandler(pool, cookie))

	// Public reference data: Next caches it without a cookie.
	router.GET("/exercises", exerciseshandler.NewExerciseHandler(pool))
	router.GET("/exercises/:id", exerciseshandler.NewGetExerciseByIDHandler(pool))

	// Routes requiring a session
	crossOrigin := http.NewCrossOriginProtection()
	// Trust the Next app for writes; every other origin still gets 403.
	if err := crossOrigin.AddTrustedOrigin(appOrigin); err != nil {
		log.Fatalf("invalid APP_ORIGIN: %v", err)
	}

	protected := router.Group("")
	protected.Use(func(c *gin.Context) {
		if err := crossOrigin.Check(c.Request); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "Cross-origin request blocked.",
			})
			return
		}
		c.Next()
	}, appmiddleware.RequireSession(pool))

	// Profile and weight classes
	protected.GET("/users/me", userhandler.NewGetMeHandler(pool))
	protected.GET("/users/:id", userhandler.NewGetUserByIDHandler(pool))
	protected.GET("/weight-classes", weightclasseshandler.NewWeightClassHandler(pool))
	protected.PATCH("/users/me", userhandler.NewPatchMeHandler(pool))
	protected.POST("/users/me/profile-image", userhandler.NewUploadProfileImageHandler(pool, profileImages))
	protected.DELETE("/users/me/profile-image", userhandler.NewDeleteProfileImageHandler(pool, profileImages))
	protected.DELETE("/users/me", userhandler.NewDeleteMeHandler(pool, cookie, profileImages))

	// Leaderboards
	protected.GET("/leaderboards/exercises/:exerciseId", leaderboardshandler.NewListHandler(pool))
	protected.GET("/leaderboards/exercises/:exerciseId/weight-classes/:weightClassId", leaderboardshandler.NewListHandler(pool))
	protected.GET("/leaderboards/random", leaderboardshandler.NewRandomHandler(pool))

	// Lift records
	protected.POST("/lifts", liftshandler.NewCreateHandler(pool))
	protected.GET("/lifts/me", liftshandler.NewListMineHandler(pool))
	protected.GET("/lifts/users/:id", liftshandler.NewListByUserHandler(pool))
	protected.GET("/lifts/:id", liftshandler.NewGetLiftByIDHandler(pool))
	protected.PATCH("/lifts/:id", liftshandler.NewUpdateHandler(pool))
	protected.DELETE("/lifts/:id", liftshandler.NewDeleteHandler(pool))

	// Session
	protected.POST("/auth/logout", authhandler.NewLogoutHandler(pool, cookie))
}
