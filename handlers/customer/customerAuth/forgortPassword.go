package customerAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Forgot Password
// @Description Forgot Password
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.CustomerForgotPasswordReqDto true "forgot password for Customer"
// @Produce json
// @Success 200 {object} customerAuth.CustomerForgotPasswordResDto
// @Router /customer/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customers")
		subadminColl = database.GetCollection("subadmin")
		otpColl      = database.GetCollection("otp")
		data         customerAuth.CustomerForgotPasswordReqDto
		customer     entity.CustomerEntity
		subadmin     entity.SubadminEntity
		role         string
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerForgotPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	customerFilter := bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}, "isDeleted": false}

	err = customerColl.FindOne(ctx, customerFilter).Decode(&customer)
	if err == mongo.ErrNoDocuments {
		subadminFilter := bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}
		err = subadminColl.FindOne(ctx, subadminFilter).Decode(&subadmin)
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(customerAuth.CustomerForgotPasswordResDto{
				Status:  false,
				Message: "No customer found",
			})
		} else if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerForgotPasswordResDto{
				Status:  false,
				Message: "Internal server error, while getting the subadmin: " + err.Error(),
			})
		}
		role = "subadmin"
	} else if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerForgotPasswordResDto{
			Status:  false,
			Message: "Internal server error, while getting the customer: " + err.Error(),
		})
	} else {
		role = "customer"
	}

	if (role == "customer" && customer.IsBlocked) || (role == "subadmin" && subadmin.IsBlocked) {
		return c.Status(400).JSON(customerAuth.CustomerForgotPasswordResDto{
			Status:  false,
			Message: "User is blocked. Cannot send forgot password email.",
		})
	}

	otp := utils.Generate6DigitOtp()

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     data.Email,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerForgotPasswordResDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	var name string
	if role == "customer" {
		name = customer.Name
	} else {
		name = subadmin.Name
	}

	err = utils.SendTransactionalEmail(data.Email, name, otp)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerForgotPasswordResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.CustomerForgotPasswordResDto{
		Status:  true,
		Message: "Successfully sent 6-digit OTP.",
	})
}
