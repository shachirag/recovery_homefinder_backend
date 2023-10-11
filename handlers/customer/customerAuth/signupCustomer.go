package customerAuthentication

import (
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/utils"

	"github.com/gofiber/fiber/v2"
)

// @Summary Signup customer
// @Description SignupCustomer
// @Tags customer authorization
// @Param signup body customerAuth.AddCustomerReqDto true "Details of the customer to store in DB"
// @Produce json
// @Success 200 {object} customerAuth.AddCustomerResDto
// @Router /customer/signup [post]
func SignupCustomer(c *fiber.Ctx) error {
	var (
		// customerColl = database.GetCollection("customers")
		data customerAuth.AddCustomerReqDto
		// customer     entity.CustomerEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.AddCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// // Check if email is not already used
	// filter := bson.M{
	// 	"email": strings.ToLower(data.Email),
	// }

	// exists, err := customerColl.CountDocuments(ctx, filter)
	// if err != nil {
	// 	return c.Status(500).JSON(customerAuth.AddCustomerResDto{
	// 		Status:  false,
	// 		Message: err.Error(),
	// 	})
	// }
	// if exists > 0 {
	// 	return c.Status(400).JSON(customerAuth.AddCustomerResDto{
	// 		Status:  false,
	// 		Message: "Email is already in use",
	// 	})
	// }

	// Generate a 6-digit OTP
	otp := utils.Generate6DigitOtp()

	// Send OTP to the provided email
	_, err = utils.SendEmail(data.Email, otp)
	if err != nil {
		return c.Status(500).JSON(customerAuth.AddCustomerResDto{
			Status:  false,
			Message: "Failed to send OTP email: " + err.Error(),
		})
	}

	// Verify OTP (assuming you have an endpoint for OTP verification)
	// if !verifyOTP(data.Email, data.OTP) {
	// 	return c.Status(400).JSON(customerAuth.AddCustomerResDto{
	// 		Status:  false,
	// 		Message: "Invalid OTP",
	// 	})
	// }

	// // Hash the password using bcrypt
	// hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.AddCustomerResDto{
	// 		Status:  false,
	// 		Message: "Failed to hash the password: " + err.Error(),
	// 	})
	// }

	// // Create the customer document to be inserted into MongoDB
	// id := primitive.NewObjectID()
	// customer = entity.CustomerEntity{
	// 	Id:    id,
	// 	Name:  data.Name,
	// 	Email: data.Email,
	// 	PhoneNumber: entity.PhoneNumber{
	// 		DialCode: data.DialCode,
	// 		Number:   data.PhoneNumber,
	// 	},
	// 	Password:  string(hashedPassword),
	// 	CreatedAt: time.Now().UTC(),
	// 	UpdatedAt: time.Now().UTC(),
	// }

	// // Insert the customer document into MongoDB
	// _, err = customerColl.InsertOne(ctx, customer)
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.AddCustomerResDto{
	// 		Status:  false,
	// 		Message: "Failed to insert admin data into MongoDB: " + err.Error(),
	// 	})
	// }

	// // create auth token
	// _secret := os.Getenv("JWT_SECRET_KEY")
	// // _token_exp := os.Getenv("JWT_SECRET_KEY_EXPIRE_MINUTES_COUNT")
	// // t, err := utils.CreateToken(user, _secret)
	// month := (time.Hour * 24) * 30
	// // Create the JWT claims, which includes the user ID and expiry time
	// claims := jtoken.MapClaims{
	// 	"Id":    customer.Id,
	// 	"email": customer.Email,
	// 	"exp":   time.Now().Add(month * 6).Unix(),
	// }
	// // Create token
	// token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	// // Generate encoded token and send it as response.
	// _token, err := token.SignedString([]byte(_secret))
	// if err != nil {
	// 	return c.Status(400).JSON(customerAuth.AddCustomerResDto{
	// 		Status:  false,
	// 		Message: "Token is not valid" + err.Error(),
	// 	})
	// }

	// customerRes := customerAuth.CustomerResDto{
	// 	Id:    customer.Id,
	// 	Name:  customer.Name,
	// 	Email: customer.Email,
	// 	PhoneNumber: customerAuth.PhoneNumber{
	// 		DialCode: data.DialCode,
	// 		Number:   data.PhoneNumber,
	// 	},
	// 	CreatedAt: customer.CreatedAt,
	// 	UpdatedAt: customer.UpdatedAt,
	// 	Image:     customer.Image,
	// }

	return c.Status(fiber.StatusOK).JSON(customerAuth.AddCustomerResDto{
		Status:  true,
		Message: "Customer data added successfully",
		// Customer: customerRes,
		// Token:    _token,
	})
}

// // VerifyOTP verifies the entered OTP with the stored OTP
// func verifyOTP(email, enteredOTP string) bool {
// 	var (
// 		otpColl = database.GetCollection("otp")
// 		otpData entity.OtpEntity
// 	)

// 	err := otpColl.FindOne(ctx, bson.M{"email": email}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
// 	if err != nil || otpData.Otp != enteredOTP {
// 		return false
// 	}
// 	return true
// }
