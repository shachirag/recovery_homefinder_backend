package router

import (
	"os"
	"recovery_homefinder_backend/handlers"
	"recovery_homefinder_backend/handlers/admin/adminAuthentication"
	contactInfoHandlers "recovery_homefinder_backend/handlers/admin/contactInfo"
	customersHandlers "recovery_homefinder_backend/handlers/admin/customers"
	dashboardHandlers "recovery_homefinder_backend/handlers/admin/dashboard"
	googleApiHandlers "recovery_homefinder_backend/handlers/googleAPIs"
	recoveryHomesHandlers "recovery_homefinder_backend/handlers/admin/recoveryHomes"
	subadminHandlers "recovery_homefinder_backend/handlers/admin/subadmin"
	"recovery_homefinder_backend/middlewares"

	"github.com/gofiber/fiber/v2"
)

func AdminSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	// admin authentication
	admin := app.Group("/admin")
	admin.Post("/login", adminAuthentication.LoginAdmin)
	admin.Post("/verify-otp-for-login", adminAuthentication.VerifyOtpForLogin)
	admin.Post("/forgot-password", adminAuthentication.ForgotPassword)
	admin.Post("/verify-otp", adminAuthentication.VerifyOtp)
	admin.Put("/reset-password", adminAuthentication.ResetPasswordAfterOtp)
	admin.Get("/get-admin-data/:id", jwt, adminAuthentication.FetchAdminById)
	admin.Put("/update-admin-data/:id", jwt, adminAuthentication.UpdateAdmin)
	admin.Put("/change-password/:id", jwt, adminAuthentication.ChangeAdminPassword)

	// recovery Homes
	admin.Post("/add-recovery-home", jwt, recoveryHomesHandlers.AddRecoveryHomes)
	admin.Put("/delete-recovery-home/:id", jwt, recoveryHomesHandlers.DeletedRecoveryHome)
	admin.Get("/get-recovery-homes", jwt, recoveryHomesHandlers.GetRecoveryHomes)
	admin.Get("/get-recovery-home/:id", jwt, recoveryHomesHandlers.GetRecoveryHomeByID)
	admin.Put("/update-recovery-home/:id", jwt, recoveryHomesHandlers.UpdateRecoveryHome)
	admin.Get("/get-misc-data", jwt, recoveryHomesHandlers.FetchAllMiscData)

	// customers
	admin.Get("/get-customers", jwt, customersHandlers.GetCustomers)
	admin.Put("/update-user-status/:id", jwt, customersHandlers.UpdateUserBlockedStatus)
	admin.Get("/get-customer/:id", jwt, customersHandlers.FetchCustomerById)

	// subadmin
	admin.Post("/add-subadmin", jwt, subadminHandlers.AddSubAdmin)
	admin.Get("/get-subadmins", jwt, subadminHandlers.GetSubadmins)
	admin.Get("/get-subadmin/:id", jwt, subadminHandlers.FetchSubadminId)
	admin.Put("/update-subadmin-status/:id", jwt, subadminHandlers.UpdateSubadminBlockedStatus)
	admin.Get("/get-subadmin-recovery-homes", jwt, subadminHandlers.GetRecoveryHomes)

	//dashboard
	admin.Get("/total-counts", jwt, dashboardHandlers.CountAll)

	//add contact info
	admin.Get("/get-contact-info/:id", jwt, contactInfoHandlers.FetchContactInfoById)
	admin.Put("/update-contact-info/:id", jwt, contactInfoHandlers.UpdateContactInfo)

	// Google APIs
	app.Get("/placeId", jwt, googleApiHandlers.GooglePlacesAutocomplete)
	app.Get("/place-details", jwt, googleApiHandlers.GooglePlaceAddressComponents)
}
