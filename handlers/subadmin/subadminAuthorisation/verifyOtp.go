package subadminAuth

// import (
// 	"recovery_homefinder_backend/database"
// 	"recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
// 	"recovery_homefinder_backend/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// // @Summary Verify subadmin OTP
// // @Description Verify the entered 6 digit OTP
// // @Tags subadmin authorization
// // @Accept application/json
// // @Param subadmin body subadminAuthorization.VerifyOtpRequest true "Verify 6 digit OTP"
// // @Produce json
// // @Success 200 {object} subadminAuthorization.VerifyOtpResponse
// // @Router /subdmin/verify-otp [post]
// func VerifyOtp(c *fiber.Ctx) error {
// 	var (
// 		otpColl = database.GetCollection("otp")
// 		data    subadminAuthorization.VerifyOtpRequest
// 		otpData entity.OtpEntity
// 	)

// 	// Parsing the request body
// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(subadminAuthorization.VerifyOtpResponse{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	// Error handling
// 	if data.EnteredOTP == "" {
// 		return c.Status(400).JSON(subadminAuthorization.VerifyOtpResponse{
// 			Status:  false,
// 			Message: "Please enter the OTP",
// 		})
// 	}

// 	// Find the admin with email address from client
// 	err = otpColl.FindOne(ctx, bson.M{"email": data.Email}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
// 	if err != nil {
// 		// Check if there is no documents found error
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(400).JSON(subadminAuthorization.VerifyOtpResponse{
// 				Status:  false,
// 				Message: "Invalid OTP",
// 			})
// 		}

// 		return c.Status(500).JSON(subadminAuthorization.VerifyOtpResponse{
// 			Status:  false,
// 			Message: "Internal server error, while getting the subadmin: " + err.Error(),
// 		})
// 	}

// 	// Compare the entered OTP with the OTP from the database
// 	if data.EnteredOTP != otpData.Otp {
// 		return c.Status(400).JSON(subadminAuthorization.VerifyOtpResponse{
// 			Status:  false,
// 			Message: "Invalid OTP",
// 		})
// 	}

// 	return c.Status(200).JSON(subadminAuthorization.VerifyOtpResponse{
// 		Status:  true,
// 		Message: "OTP verified successfully",
// 	})
// }
