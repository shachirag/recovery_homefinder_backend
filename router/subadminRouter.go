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
	subadmin.Post("/login", subadminAuth.LoginAdmin)
	subadmin.Post("/verify-otp-for-login", subadminAuth.VerifyOtpForLogin)
	subadmin.Post("/forgot-password", subadminAuth.ForgotPassword)
	subadmin.Post("/verify-otp", subadminAuth.VerifyOtp)
	subadmin.Put("/reset-password", subadminAuth.ResetPasswordAfterOtp)
	subadmin.Get("/get-subadmin-data/:id", subadminAuth.FetchSubadminById)
	subadmin.Put("/update-subadmin-data/:id", jwt, subadminAuth.UpdateSubadmin)
	subadmin.Put("/change-password/:id", jwt, subadminAuth.ChangeSubadminPassword)

	// recovery homes
	subadmin.Post("/add-recovery-home", jwt, home.AddRecoveryHomes)
	subadmin.Put("/update-recovery-home/:id", jwt, home.UpdateRecoveryHome)
	subadmin.Get("/get-recovery-homes", jwt, home.GetRecoveryHomes)
	subadmin.Get("/get-recovery-home/:id", jwt, home.GetRecoveryHomeByID)
	subadmin.Put("/delete-recovery-home/:id", jwt, home.DeletedRecoveryHome)
	subadmin.Get("/get-misc-data", jwt, home.FetchAllMiscData)

	//contactInfo
	// subadmin.Post("/add-contact-info", jwt, contactInfo.AddContactInfo)
	subadmin.Put("/update-contact-info/:id", jwt, contactInfo.UpdateContactInfo)
	subadmin.Get("/get-contact-info/:id", jwt, contactInfo.FetchContactInfoById)

	//dashboard
	subadmin.Get("/get-counts", jwt, dashboard.CountAll)
}
