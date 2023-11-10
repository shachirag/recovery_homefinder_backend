package customerAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Change customer Password
// @Description change customer Password
// @Tags customer authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "customer ID"
// @Param customer body customerAuth.ChangeCustomerPasswordReqDto true "Change password of customer"
// @Produce json
// @Success 200 {object} customerAuth.ChangeCustomerPasswordResDto
// @Router /customer/change-password/{id} [put]
func ChangeCustomerPassword(c *fiber.Ctx) error {

	// isBlocked, err := handlers.IsUserBlocked(c)
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
	// 		Status:  false,
	// 		Message: err.Error(),
	// 	})
	// }

	// // Check if the user is blocked
	// if isBlocked {
	// 	return c.Status(fiber.StatusForbidden).JSON(customerAuth.ChangeCustomerPasswordResDto{
	// 		Status:  false,
	// 		Message: "User is blocked",
	// 	})
	// }

	var (
		customerColl = database.GetCollection("customers")
		data         customerAuth.ChangeCustomerPasswordReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	// Get the customer ID from the request parameters
	customerID := c.Params("id")

	// Convert the admin ID string to primitive.ObjectID
	objID, err := primitive.ObjectIDFromHex(customerID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	// Find the customer document in MongoDB based on the provided admin ID
	filter := bson.M{"_id": objID}

	// Find the customer document in MongoDB
	result := customerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.ChangeCustomerPasswordResDto{
				Status:  false,
				Message: "customer not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Error by finding admin " + err.Error(),
		})
	}

	// Decode the customer data
	var customer entity.CustomerEntity
	err = result.Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	// Validate the current password
	err = bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(data.CurrentPassword))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Current password is incorrect",
		})
	}

	// Hash the new password
	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), 6)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to hash the new password",
		})
	}

	// Update the customer document with the new password
	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	// Execute the update operation
	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to update customer password in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "customer not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "customer password updated successfully",
	})
}
