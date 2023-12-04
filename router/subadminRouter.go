package router

import (
	"os"
	"recovery_homefinder_backend/handlers"
	"recovery_homefinder_backend/handlers/subadmin/contactInfo"
	"recovery_homefinder_backend/handlers/subadmin/dashboard"
	home "recovery_homefinder_backend/handlers/subadmin/recoveryHomes"
	subadminAuth "recovery_homefinder_backend/handlers/subadmin/subadminAuthorisation"
	"recovery_homefinder_backend/middlewares"

	"github.com/gofiber/fiber/v2"
)

func SubadminSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	subadmin := app.Group("/subadmin")

	//Authorization
	subadmin.Get("/get-info/:id", jwt, handlers.UserBlockMiddleware, subadminAuth.FetchSubadminById)
	subadmin.Put("/update-info/:id", jwt, handlers.UserBlockMiddleware, subadminAuth.UpdateSubadmin)
	subadmin.Put("/change-password/:id", jwt, handlers.UserBlockMiddleware, subadminAuth.ChangeSubadminPassword)

	// recovery homes
	subadmin.Post("/add-recovery-home", jwt, handlers.UserBlockMiddleware, home.AddRecoveryHomes)
	subadmin.Put("/update-recovery-home/:id", jwt, handlers.UserBlockMiddleware, home.UpdateRecoveryHome)
	subadmin.Get("/get-recovery-homes", jwt, handlers.UserBlockMiddleware, handlers.UserBlockMiddleware, home.GetRecoveryHomes)
	subadmin.Get("/get-recovery-home/:id", jwt, handlers.UserBlockMiddleware, home.GetRecoveryHomeByID)
	subadmin.Put("/delete-recovery-home/:id", jwt, handlers.UserBlockMiddleware, home.DeletedRecoveryHome)
	subadmin.Get("/get-misc-data", jwt, handlers.UserBlockMiddleware, home.FetchAllMiscData)

	//contactInfo
	subadmin.Put("/update-contact-info/:id", jwt, handlers.UserBlockMiddleware, contactInfo.UpdateContactInfo)
	subadmin.Get("/get-contact-info/:id", jwt, handlers.UserBlockMiddleware, contactInfo.FetchContactInfoById)

	//dashboard
	subadmin.Get("/get-counts", jwt, handlers.UserBlockMiddleware, dashboard.CountAll)
}
