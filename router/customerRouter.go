package router

import (
	"os"
	"recovery_homefinder_backend/handlers"
	customerAuthentication "recovery_homefinder_backend/handlers/customer/customerAuth"
	recoveryhomeHandlers "recovery_homefinder_backend/handlers/customer/recoveryHomes"
	"recovery_homefinder_backend/middlewares"

	"github.com/gofiber/fiber/v2"
)

func CustomerSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)
	app.Get("/get-data", customerAuthentication.ConvertEmailsToLowerCase)



	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	// customer authentication
	customer := app.Group("/customer")
	customer.Post("/login", customerAuthentication.LoginCustomer)
	customer.Post("/social-login", customerAuthentication.SocialLoginCustomer)
	customer.Post("/forgot-password", customerAuthentication.ForgotPassword)
	customer.Post("/verify-otp", customerAuthentication.VerifyOtp)
	customer.Put("/reset-password", customerAuthentication.ResetPasswordAfterOtp)
	customer.Post("/signup", customerAuthentication.SignupCustomer)
	customer.Post("/social-signup", customerAuthentication.SocialSignupCustomer)
	customer.Post("/verify-otp-for-signup", customerAuthentication.VerifyOtpForSignup)
	customer.Put("/update-customer-data/:id", jwt, handlers.UserBlockMiddleware, customerAuthentication.UpdateCustomer)
	customer.Put("/change-password/:id", jwt, handlers.UserBlockMiddleware, customerAuthentication.ChangeCustomerPassword)
	customer.Get("/get-customer-data/:id", jwt, handlers.UserBlockMiddleware, customerAuthentication.FetchCustomerById)
	customer.Put("/delete-account/:id", jwt, customerAuthentication.DeleteAccount)

	// recovery homes
	customer.Get("/recovery-homes", jwt, recoveryhomeHandlers.GetAllRecoveryHomes)
	customer.Get("/get-recovery-homes", recoveryhomeHandlers.GetAllRecoveryHomes)
	customer.Get("/subadmin-recovery-homes", jwt, recoveryhomeHandlers.GetSubadminHomes)
	customer.Put("/update-beds/:id", jwt, recoveryhomeHandlers.UpdateBeds)
	customer.Get("/liked-recovery-homes", jwt, recoveryhomeHandlers.GetLikedRecoveryHomes)
	customer.Get("/recovery-home/:id", jwt, recoveryhomeHandlers.GetRecoverHomeByID)
	customer.Get("/get-recovery-home/:id", recoveryhomeHandlers.GetRecoverHomeByID)
	customer.Post("/add-favourite", jwt, recoveryhomeHandlers.LikeRecoveryHome)
	customer.Delete("/dislike-home", jwt, recoveryhomeHandlers.DislikeHome)
	customer.Get("/misc-data", jwt, recoveryhomeHandlers.FetchAllMiscData)
	customer.Get("/get-misc-data", recoveryhomeHandlers.FetchAllMiscData)
}
