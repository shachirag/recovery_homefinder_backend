package router

import (
	"recovery_homefinder_backend/handlers"
	"recovery_homefinder_backend/handlers/admin/adminAuthentication"
	contactInfoHandlers "recovery_homefinder_backend/handlers/admin/contactInfo"
	customersHandlers "recovery_homefinder_backend/handlers/admin/customers"
	dashboardHandlers "recovery_homefinder_backend/handlers/admin/dashboard"
	recoveryHomesHandlers "recovery_homefinder_backend/handlers/admin/recoveryHomes"
	subadminHandlers "recovery_homefinder_backend/handlers/admin/subadmin"

	"github.com/gofiber/fiber/v2"
)

func AdminSetupsRoutes(app *fiber.App) {

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	/* ---------- Protected Routes ----- */
	// secret := os.Getenv("JWT_SECRET_KEY")
	// jwt := middlewares.NewAuthMiddleware(secret)

	// admin authentication
	admin := app.Group("/admin")
	admin.Post("/login", adminAuthentication.LoginAdmin)
	admin.Post("/verify-otp-for-login", adminAuthentication.VerifyOtpForLogin)
	admin.Get("/get-admin-data/:id", adminAuthentication.FetchAdminById)
	admin.Put("/update-admin-data/:id", adminAuthentication.UpdateAdmin)
	admin.Put("/change-password/:id", adminAuthentication.ChangeAdminPassword)

	// recovery Homes
	admin.Post("/add-recovery-home", recoveryHomesHandlers.AddRecoveryHomes)
	admin.Put("/delete-recovery-home/:id", recoveryHomesHandlers.DeletedRecoveryHome)
	admin.Get("/get-recovery-homes", recoveryHomesHandlers.GetRecoveryHomes)
	admin.Get("/get-recovery-home/:id", recoveryHomesHandlers.GetRecoveryHomeByID)
	admin.Put("/update-recovery-home/:id", recoveryHomesHandlers.UpdateRecoveryHome)
	admin.Get("/get-misc-data", recoveryHomesHandlers.FetchAllMiscData)

	// customers
	admin.Get("/get-customers", customersHandlers.GetCustomers)
	admin.Put("/update-user-status/:id", customersHandlers.UpdateUserBlockedStatus)
	admin.Get("/get-customer/:id", customersHandlers.FetchCustomerById)

	//subadmin
	admin.Post("/add-subadmin", subadminHandlers.AddSubAdmin)
	admin.Get("/get-subadmins", subadminHandlers.GetSubadmins)
	admin.Get("/get-subadmin/:id", subadminHandlers.FetchSubadminId)
	admin.Put("/update-subadmin-status/:id", subadminHandlers.UpdateSubadminBlockedStatus)
	admin.Get("/get-subadmin-recovery-homes", subadminHandlers.GetRecoveryHomes)

	//dashboard
	admin.Get("/total-counts", dashboardHandlers.CountAll)

	//add contact info
	admin.Post("/add-contact-info", contactInfoHandlers.AddContactInfo)
	admin.Get("/get-contact-info/:id", contactInfoHandlers.FetchContactInfoById)
	admin.Put("/update-contact-info/:id", contactInfoHandlers.UpdateContactInfo)
}
