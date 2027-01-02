package route

import (
	achievementhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/achievement"
	authhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/auth"
	exercisehandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/exercise"
	"kheun-Lift-backend-go/services/api/internal/api/http/handler/healthcheck"
	leaderboardhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/leaderboard"
	lifthandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/lift"
	userhandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/user"
	weightclasshandler "kheun-Lift-backend-go/services/api/internal/api/http/handler/weightclass"
	appmiddleware "kheun-Lift-backend-go/services/api/internal/api/http/middleware"

	"github.com/gin-gonic/gin"
)

// Handlers holds every handler, built in server/dependency.go.
type Handlers struct {
	Achievement *achievementhandler.Handler
	Auth        *authhandler.Handler
	Exercise    *exercisehandler.Handler
	Leaderboard *leaderboardhandler.Handler
	Lift        *lifthandler.Handler
	User        *userhandler.Handler
	WeightClass *weightclasshandler.Handler
}

func Setup(
	router *gin.Engine,
	appOrigin string,
	sessionFinder appmiddleware.SessionFinder,
	handlers Handlers,
) {
	// CORS must be registered before any route so preflight (OPTIONS) requests are answered.
	router.Use(appmiddleware.CORS(appOrigin))
	// Every route, public login/register included: only the Next app may send writes from a browser.
	router.Use(appmiddleware.CrossOrigin(appOrigin))

	router.GET("/health", healthcheck.Handle)

	// Public authentication
	// These limits are per IP, and a whole gym can share one. Sign-up takes two requests per person.
	// Own limiter: a burst of sign-ups must not block login.
	signupRateLimit := appmiddleware.RateLimit(20)
	router.POST("/auth/register", signupRateLimit, handlers.Auth.Register)
	router.POST("/auth/register/verify", signupRateLimit, handlers.Auth.VerifyRegistration)
	// Wrong passwords have a stricter limit of their own in the handler.
	authRateLimit := appmiddleware.RateLimit(30)
	router.POST("/auth/login", authRateLimit, handlers.Auth.Login)
	// Own limiter: a login burst must not block reset, and the reverse.
	passwordRateLimit := appmiddleware.RateLimit(5)
	router.POST("/auth/password/forgot", passwordRateLimit, handlers.Auth.ForgotPassword)
	router.POST("/auth/password/reset", passwordRateLimit, handlers.Auth.ResetPassword)

	// Public reference data: Next caches it without a cookie.
	router.GET("/exercises", handlers.Exercise.List)

	// Routes requiring a session
	protected := router.Group("")
	protected.Use(appmiddleware.RequireSession(sessionFinder))

	// Profile and weight classes
	protected.GET("/users/me", handlers.User.GetMe)
	protected.GET("/users/:id", handlers.User.GetByID)
	protected.GET("/users/:id/achievements", handlers.Achievement.ListByUser)
	protected.GET("/weight-classes", handlers.WeightClass.List)
	protected.PATCH("/users/me", handlers.User.UpdateMe)
	protected.PATCH("/users/me/achievements", handlers.Achievement.UpdateShown)
	protected.POST("/users/me/profile-image", handlers.User.UploadProfileImage)
	protected.DELETE("/users/me/profile-image", handlers.User.DeleteProfileImage)
	protected.DELETE("/users/me", handlers.User.DeleteMe)

	// Leaderboards
	protected.GET("/leaderboards/exercises/:exerciseId", handlers.Leaderboard.List)
	protected.GET("/leaderboards/exercises/:exerciseId/weight-classes/:weightClassId", handlers.Leaderboard.List)
	protected.GET("/leaderboards/me", handlers.Leaderboard.Me)

	// Lifts
	protected.POST("/lifts", handlers.Lift.Create)
	protected.GET("/lifts/me", handlers.Lift.ListMine)
	protected.GET("/lifts/users/:id", handlers.Lift.ListByUser)
	protected.GET("/lifts/:id", handlers.Lift.GetByID)
	protected.PATCH("/lifts/:id", handlers.Lift.Update)
	protected.DELETE("/lifts/:id", handlers.Lift.Delete)

	// Admin
	admin := protected.Group("/admin", appmiddleware.RequireAdmin)
	admin.GET("/lifts", handlers.Lift.ListForAdmin)
	admin.GET("/users", handlers.User.ListForAdmin)
	admin.GET("/users/:id", handlers.User.GetByIDForAdmin)
	admin.GET("/users/:id/lifts", handlers.Lift.ListByUserForAdmin)
	admin.PATCH("/lifts/:id/status", handlers.Lift.UpdateStatus)
	admin.GET("/video-check-logs", handlers.Lift.ListVideoCheckLogsForAdmin)
	admin.GET("/video-check-stats", handlers.Lift.GetVideoCheckStatsForAdmin)

	// Session
	protected.POST("/auth/logout", handlers.Auth.Logout)
}
