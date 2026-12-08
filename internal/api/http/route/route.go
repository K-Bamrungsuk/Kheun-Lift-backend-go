package route

import (
	exercisehandler "kheun-Lift-backend-go/internal/api/http/handler/exercise"
	"kheun-Lift-backend-go/internal/api/http/handler/healthcheck"
	weightclasshandler "kheun-Lift-backend-go/internal/api/http/handler/weightclass"
	appmiddleware "kheun-Lift-backend-go/internal/api/http/middleware"
	authhandler "kheun-Lift-backend-go/internal/auth/handler"
	leaderboardshandler "kheun-Lift-backend-go/internal/leaderboards/handler"
	liftshandler "kheun-Lift-backend-go/internal/lifts/handler"
	userhandler "kheun-Lift-backend-go/internal/user/handler"
	userrepository "kheun-Lift-backend-go/internal/user/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Handlers holds the handlers already moved to the layered structure.
type Handlers struct {
	Exercise    *exercisehandler.Handler
	WeightClass *weightclasshandler.Handler
}

func Setup(
	router *gin.Engine,
	pool *pgxpool.Pool,
	appOrigin string,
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
	router.POST("/auth/register", authRateLimit, authhandler.NewRegisterHandler(pool))
	router.POST("/auth/login", authRateLimit, authhandler.NewLoginHandler(pool, cookie))

	// Public reference data: Next caches it without a cookie.
	router.GET("/exercises", handlers.Exercise.List)
	router.GET("/exercises/:id", handlers.Exercise.GetByID)

	// Routes requiring a session
	protected := router.Group("")
	protected.Use(appmiddleware.RequireSession(pool))

	// Profile and weight classes
	protected.GET("/users/me", userhandler.NewGetMeHandler(pool))
	protected.GET("/users/:id", userhandler.NewGetUserByIDHandler(pool))
	protected.GET("/weight-classes", handlers.WeightClass.List)
	protected.PATCH("/users/me", userhandler.NewPatchMeHandler(pool))
	protected.POST("/users/me/profile-image", userhandler.NewUploadProfileImageHandler(pool, profileImages))
	protected.DELETE("/users/me/profile-image", userhandler.NewDeleteProfileImageHandler(pool, profileImages))
	protected.DELETE("/users/me", userhandler.NewDeleteMeHandler(pool, cookie, profileImages))

	// Leaderboards
	protected.GET("/leaderboards/exercises/:exerciseId", leaderboardshandler.NewListHandler(pool))
	protected.GET("/leaderboards/exercises/:exerciseId/weight-classes/:weightClassId", leaderboardshandler.NewListHandler(pool))
	protected.GET("/leaderboards/me", leaderboardshandler.NewMeHandler(pool))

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
