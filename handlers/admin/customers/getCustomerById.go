package customersHandlers

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/customers"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch Customer By ID
// @Description Fetch Customer By ID
// @Tags customers in admin pannel
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "Customer ID"
// @Produce json
// @Success 200 {object} customers.GetCustomersResDto
// @Router /admin/get-customer/{id} [get]
func FetchCustomerById(c *fiber.Ctx) error {
	// Get the admin ID from the URL parameter
	customerId := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(customerId)

	if err != nil {
		return c.Status(400).JSON(customers.GetCustomersResDto{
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
			return c.Status(fiber.StatusNotFound).JSON(customers.GetCustomersResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customers.GetCustomersResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	// Convert customer to the response model (customerRes)
	customerRes := customers.CustomerRes{
		Id:          customer.Id,
		Name:        customer.Name,
		Email:       customer.Email,
		Image:       customer.Image,
		PhoneNumber: customers.PhoneNumber(customer.PhoneNumber),
		CreatedAt:   customer.CreatedAt,
		UpdatedAt:   customer.UpdatedAt,
		IsBlocked:   customer.IsBlocked,
	}

	return c.Status(fiber.StatusOK).JSON(customers.GetCustomersResDto{
		Status:   true,
		Message:  "customer data retrieved successfully",
		Customer: customerRes,
	})
}
