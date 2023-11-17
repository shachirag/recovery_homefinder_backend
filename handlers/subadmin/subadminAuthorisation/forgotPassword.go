package subadminAuth

// import (
// 	"recovery_homefinder_backend/database"
// 	"recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
// 	"recovery_homefinder_backend/entity"
// 	"recovery_homefinder_backend/utils"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary Forgot subadmin Password
// // @Description Send 6 digit OTP to email
// // @Tags subadmin authorization
// // @Accept application/json
// // @Param subadmin body subadminAuthorization.SubadminForgotPassword true "Send 6 digit OTP to email"
// // @Produce json
// // @Success 200 {object} subadminAuthorization.SubadminForgotPasswordResDto
// // @Router /subadmin/forgot-password [post]
// func ForgotPassword(c *fiber.Ctx) error {
// 	var (
// 		subadminColl = database.GetCollection("subadmin")
// 		otpColl      = database.GetCollection("otp")
// 		data         subadminAuthorization.SubadminForgotPassword
// 		subadmin     entity.SubadminEntity
// 	)

// 	// Parsing the request body
// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(subadminAuthorization.SubadminForgotPasswordResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	// Find the subadmin with email address from client
// 	err = subadminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&subadmin)
// 	if err != nil {
// 		// Check if there is no documents found error
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(404).JSON(subadminAuthorization.SubadminForgotPasswordResDto{
// 				Status:  false,
// 				Message: "No subadmin found",
// 			})
// 		}

// 		return c.Status(500).JSON(subadminAuthorization.SubadminForgotPasswordResDto{
// 			Status:  false,
// 			Message: "Internal server error, while getting the subadmin: " + err.Error(),
// 		})
// 	}

// 	// Generate 4-digit OTP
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
// 		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.SubadminForgotPasswordResDto{
// 			Status:  false,
// 			Message: "Failed to store OTP in the database: " + err.Error(),
// 		})
// 	}

// 	// Sending email to the recipient with the OTP
// 	_, err = utils.SendEmail(data.Email, otp)
// 	if err != nil {
// 		return c.Status(500).JSON(subadminAuthorization.SubadminForgotPasswordResDto{
// 			Status:  false,
// 			Message: "Internal server error, while sending email: " + err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(subadminAuthorization.SubadminForgotPasswordResDto{
// 		Status:  true,
// 		Message: "Successfully send 6 digit OTP.",
// 	})
// }
