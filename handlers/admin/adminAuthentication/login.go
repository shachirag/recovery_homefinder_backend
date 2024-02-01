package adminAuthentication

// import (
// 	"recovery_homefinder_backend/database"
// 	adminAuth "recovery_homefinder_backend/dto/admin/adminAuth"
// 	"recovery_homefinder_backend/dto/customer/customerAuth"
// 	"recovery_homefinder_backend/entity"
// 	"recovery_homefinder_backend/utils"
// 	"strings"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"golang.org/x/crypto/bcrypt"
// )

// // @Summary send 6 digit otp for Login Admin
// // @Description send 6 digit otp for Login Admin
// // @Tags admin authorization
// // @Accept application/json
// // @Param admin body adminAuth.LoginAdminReqDto true "send 6 digit otp for Login Admin"
// // @Produce json
// // @Success 200 {object} adminAuth.LoginAdminResDto
// // @Router /admin-subadmin/login [post]
// func LoginAdmin(c *fiber.Ctx) error {
// 	var (
// 		adminColl    = database.GetCollection("admin")
// 		subadminColl = database.GetCollection("subadmin")
// 		otpColl      = database.GetCollection("otp")
// 		data         adminAuth.LoginAdminReqDto
// 		admin        entity.AdminEntity
// 		subadmin     entity.SubadminEntity
// 	)

// 	// Parsing the request body
// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}
// 	// email := strings.ToLower(data.Email)
// 	email := data.Email
// 	// Find the user with email address in admin collection
// 	err = adminColl.FindOne(ctx, bson.M{"email": email}).Decode(&admin)
// 	if err != nil {
// 		// If not found in admin collection, check subadmin collection
// 		err = subadminColl.FindOne(ctx, bson.M{"email": email}).Decode(&subadmin)
// 		if err != nil {
// 			// Check if there is no documents found error in both collections
// 			if err == mongo.ErrNoDocuments {
// 				return c.Status(404).JSON(adminAuth.LoginAdminResDto{
// 					Status:  false,
// 					Message: "Email does not exists",
// 				})
// 			}

// 			return c.Status(500).JSON(adminAuth.LoginAdminResDto{
// 				Status:  false,
// 				Message: "Internal server error while getting the admin/subadmin: " + err.Error(),
// 			})
// 		}
// 	}

// 	if subadmin.Id != primitive.NilObjectID {
// 		// Check if it's a subadmin account
// 		if subadmin.IsBlocked {
// 			return c.Status(fiber.StatusUnauthorized).JSON(adminAuth.LoginAdminResDto{
// 				Status:  false,
// 				Message: "You are blocked by the administrator",
// 			})
// 		}

// 		// Checking if passwords match for subadmin
// 		err = bcrypt.CompareHashAndPassword([]byte(subadmin.Password), []byte(strings.TrimSpace(data.Password)))
// 		if err != nil {
// 			return c.Status(400).JSON(adminAuth.LoginAdminResDto{
// 				Status:  false,
// 				Message: "Invalid credentials",
// 			})
// 		}

// 		// Rest of the subadmin authentication logic...
// 	} else if admin.Id != primitive.NilObjectID {
// 		// Check if it's an admin account

// 		// Checking if passwords match for admin
// 		err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(strings.TrimSpace(data.Password)))
// 		if err != nil {
// 			return c.Status(400).JSON(adminAuth.LoginAdminResDto{
// 				Status:  false,
// 				Message: "Invalid credentials",
// 			})
// 		}

// 	} else {
// 		// Handle scenario where neither admin nor subadmin is found for provided email
// 		return c.Status(404).JSON(adminAuth.LoginAdminResDto{
// 			Status:  false,
// 			Message: "No admin or subadmin found with the provided email",
// 		})
// 	}

// 	// Generate a 6-digit OTP
// 	otp := utils.Generate6DigitOtp()
// 	// Store the OTP in the forgotPassword collection
// 	otpData := entity.OtpEntity{
// 		Id:        primitive.NewObjectID(),
// 		Otp:       otp,
// 		Email:     data.Email,
// 		CreatedAt: time.Now().UTC(),
// 	}

// 	_, err = otpColl.InsertOne(ctx, otpData)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerForgotPasswordResDto{
// 			Status:  false,
// 			Message: "Failed to store OTP in the database: " + err.Error(),
// 		})
// 	}

// 	var name string

// 	if subadmin.Id != primitive.NilObjectID {
// 		name = subadmin.Name
// 	} else if admin.Id != primitive.NilObjectID {
// 		name = admin.Name
// 	} else {
// 		return c.Status(404).JSON(adminAuth.LoginAdminResDto{
// 			Status:  false,
// 			Message: "No admin or subadmin found with the provided email",
// 		})
// 	}

// 	// Sending email to the recipient with the OTP
// 	err = utils.SendTransactionalLoginEmail(email, name, otp)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.CustomerForgotPasswordResDto{
// 			Status:  false,
// 			Message: "Internal server error, while sending email: " + err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(adminAuth.LoginAdminResDto{
// 		Status:  true,
// 		Message: "Successfully sent 6-digit OTP.",
// 	})
// }
