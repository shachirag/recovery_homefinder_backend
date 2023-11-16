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

	var customer entity.CustomerEntity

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

	// Check if the customer is nil
	if &customer == nil {
		return c.Status(500).JSON(customerAuth.GetCustomerResDto{
			Status:  false,
			Message: "Customer not found",
		})
	}

	// Ensure customer is not nil before accessing IsBlocked
	if customer.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.GetCustomerResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}


	return c.Status(fiber.StatusOK).JSON(customerAuth.GetCustomerResDto{
		Status:   true,
		Message:  "customer data retrieved successfully",
		Customer: &customerRes,
	})
}
