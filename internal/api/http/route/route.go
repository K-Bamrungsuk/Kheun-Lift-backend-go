package route

import (
	authhandler "kheun-Lift-backend-go/internal/api/http/handler/auth"
	exercisehandler "kheun-Lift-backend-go/internal/api/http/handler/exercise"
	"kheun-Lift-backend-go/internal/api/http/handler/healthcheck"
	leaderboardhandler "kheun-Lift-backend-go/internal/api/http/handler/leaderboard"
	lifthandler "kheun-Lift-backend-go/internal/api/http/handler/lift"
	weightclasshandler "kheun-Lift-backend-go/internal/api/http/handler/weightclass"
	appmiddleware "kheun-Lift-backend-go/internal/api/http/middleware"
	userhandler "kheun-Lift-backend-go/internal/user/handler"
	userrepository "kheun-Lift-backend-go/internal/user/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Handlers holds the handlers already moved to the layered structure.
type Handlers struct {
	Auth        *authhandler.Handler
	Exercise    *exercisehandler.Handler
	Leaderboard *leaderboardhandler.Handler
	Lift        *lifthandler.Handler
	WeightClass *weightclasshandler.Handler
}

func Setup(
	router *gin.Engine,
	pool *pgxpool.Pool,
	appOrigin string,
	sessionFinder appmiddleware.SessionFinder,
	cookie appmiddleware.SessionCookie,
	profileImages *userrepository.ProfileImageStore,
	handlers Handlers,
) {
	// CORS must be registered before any route so preflight (OPTIONS) requests are answered.
	router.Use(appmiddleware.CORS(appOrigin))
	// Every route, public login/register included: only the Next app may send writes from a browser.
	router.Use(appmiddleware.CrossOrigin(appOrigin))

	router.GET("/health", healthcheck.Handle)

	// Public authentication
	authRateLimit := appmiddleware.RateLimit()
	router.POST("/auth/register", authRateLimit, handlers.Auth.Register)
	router.POST("/auth/login", authRateLimit, handlers.Auth.Login)

	// Public reference data: Next caches it without a cookie.
	router.GET("/exercises", handlers.Exercise.List)
	router.GET("/exercises/:id", handlers.Exercise.GetByID)

	// Routes requiring a session
	protected := router.Group("")
	protected.Use(appmiddleware.RequireSession(sessionFinder))

	// Profile and weight classes
	protected.GET("/users/me", userhandler.NewGetMeHandler(pool))
	protected.GET("/users/:id", userhandler.NewGetUserByIDHandler(pool))
	protected.GET("/weight-classes", handlers.WeightClass.List)
	protected.PATCH("/users/me", userhandler.NewPatchMeHandler(pool))
	protected.POST("/users/me/profile-image", userhandler.NewUploadProfileImageHandler(pool, profileImages))
	protected.DELETE("/users/me/profile-image", userhandler.NewDeleteProfileImageHandler(pool, profileImages))
	protected.DELETE("/users/me", userhandler.NewDeleteMeHandler(pool, cookie, profileImages))

	// Leaderboards
	protected.GET("/leaderboards/exercises/:exerciseId", handlers.Leaderboard.List)
	protected.GET("/leaderboards/exercises/:exerciseId/weight-classes/:weightClassId", handlers.Leaderboard.List)
	protected.GET("/leaderboards/me", handlers.Leaderboard.Me)

	// Lift records
	protected.POST("/lifts", handlers.Lift.Create)
	protected.GET("/lifts/me", handlers.Lift.ListMine)
	protected.GET("/lifts/users/:id", handlers.Lift.ListByUser)
	protected.GET("/lifts/:id", handlers.Lift.GetByID)
	protected.PATCH("/lifts/:id", handlers.Lift.Update)
	protected.DELETE("/lifts/:id", handlers.Lift.Delete)

	// Session
	protected.POST("/auth/logout", handlers.Auth.Logout)
}
