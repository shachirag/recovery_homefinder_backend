package customerAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch customer By ID
// @Description Fetch customer By ID
// @Tags customer authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "customer ID"
// @Produce json
// @Success 200 {object} customerAuth.GetCustomerResDto
// @Router /customer/get-customer-data/{id} [get]
func FetchCustomerById(c *fiber.Ctx) error {

	// isBlocked, err := handlers.IsUserBlocked(c)
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.GetCustomerResDto{
	// 		Status:  false,
	// 		Message: err.Error(),
	// 	})
	// }

	// // Check if the user is blocked
	// if isBlocked {
	// 	return c.Status(fiber.StatusForbidden).JSON(customerAuth.GetCustomerResDto{
	// 		Status:  false,
	// 		Message: "User is blocked",
	// 	})
	// }

	// Get the customer ID from the URL parameter
	customerId := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(customerId)

	if err != nil {
		return c.Status(400).JSON(customerAuth.GetCustomerResDto{
			Status:  false,
			Message: "invalid objectId " + err.Error(),
		})

	}

	// Get the customer collection
	customerColl := database.GetCollection("customers")

	// Find the customer by ID
	var customer entity.CustomerEntity
	err = customerColl.FindOne(ctx, bson.M{"_id": objId}).Decode(&customer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.GetCustomerResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.GetCustomerResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	// Convert customer to the response model (customerRes)
	customerRes := customerAuth.CustomerData{
		Id:          customer.Id,
		Name:        customer.Name,
		Email:       customer.Email,
		Image:       customer.Image,
		PhoneNumber: customerAuth.PhoneNumber(customer.PhoneNumber),
		Password:    customer.Password,
		CreatedAt:   customer.CreatedAt,
		UpdatedAt:   customer.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.GetCustomerResDto{
		Status:   true,
		Message:  "customer data retrieved successfully",
		Customer: customerRes,
	})
}
