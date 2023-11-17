package subadminAuth

// import (
// 	"os"
// 	"recovery_homefinder_backend/database"
// 	subadminAuthorization "recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
// 	"recovery_homefinder_backend/entity"
// 	"time"

// 	jtoken "github.com/golang-jwt/jwt/v4"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// // @Summary Verify OTP for login
// // @Description Verify the entered 6 digit OTP
// // @Tags subadmin authorization
// // @Accept application/json
// // @Param subadmin body subadminAuthorization.LoginVerifyOtpReqDto true "Verify 6 digit OTP and then login"
// // @Produce json
// // @Success 200 {object} subadminAuthorization.LoginVerifyOtpResDto
// // @Router /subadmin/verify-otp-for-login [post]
// func VerifyOtpForLogin(c *fiber.Ctx) error {
// 	var (
// 		otpColl      = database.GetCollection("otp")
// 		subadminColl = database.GetCollection("subadmin")
// 		data         subadminAuthorization.LoginVerifyOtpReqDto
// 		otpData      entity.OtpEntity
// 		subadmin     entity.SubadminEntity
// 	)

// 	// Parsing the request body
// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	// Error handling
// 	if data.EnteredOTP == "" {
// 		return c.Status(400).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Entered OTP is required",
// 		})
// 	}

// 	// Find the user with email address from client
// 	err = otpColl.FindOne(ctx, bson.M{"email": data.Email}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
// 	if err != nil {
// 		// Check if there is no documents found error
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(400).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 				Status:  false,
// 				Message: "Invalid OTP",
// 			})
// 		}

// 		return c.Status(500).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Internal server error, while getting the user: " + err.Error(),
// 		})
// 	}

// 	// Compare the entered OTP with the OTP from the database
// 	if data.EnteredOTP != otpData.Otp {

// 		return c.Status(400).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Invalid OTP",
// 		})
// 	}

// 	// Find the subadmin with the provided email
// 	err = subadminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&subadmin)
// 	if err != nil {
// 		// Handle the error, e.g., subadmin not found or database error
// 		return c.Status(400).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 			Status:  false,
// 			Message: "subdmin not found or internal server error: " + err.Error(),
// 		})
// 	}

// 	// create auth token
// 	_secret := os.Getenv("JWT_SECRET_KEY")
// 	// _token_exp := os.Getenv("JWT_SECRET_KEY_EXPIRE_MINUTES_COUNT")
// 	// t, err := utils.CreateToken(user, _secret)
// 	month := (time.Hour * 24) * 30
// 	// Create the JWT claims, which includes the user ID and expiry time
// 	claims := jtoken.MapClaims{
// 		"Id":    subadmin.Id,
// 		"email": subadmin.Email,
// 		"exp":   time.Now().Add(month * 6).Unix(),
// 	}
// 	// Create token
// 	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
// 	// Generate encoded token and send it as response.
// 	_token, err := token.SignedString([]byte(_secret))
// 	if err != nil {
// 		return c.Status(400).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(subadminAuthorization.LoginVerifyOtpResDto{
// 		Status:  true,
// 		Message: "OTP verified successfully and successfully logged in",
// 		Subadmin: subadminAuthorization.GetSubAdminRes{
// 			Id:        subadmin.Id,
// 			Name:      subadmin.Name,
// 			Email:     subadmin.Email,
// 			Image:     subadmin.Image,
// 			CreatedAt: subadmin.CreatedAt,
// 			UpdatedAt: subadmin.UpdatedAt,
// 		},
// 		Token: _token,
// 	})
// }
