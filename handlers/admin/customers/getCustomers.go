package customersHandlers

import (
	"context"
	"math"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/customers"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Get customers With Pagination
// @Tags customers in admin pannel
// @Summary Get customers With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the customers (default: 1)"
// @Param perPage query int false "Limit of customers to fetch (default: 10)"
// @Param name query string false "Search customers by name"
// @Produce json
// @Success 200 {object} customers.GetCustomerResDto
// @Router /admin/get-customers [get]
func GetCustomers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "10"))
	name := c.Query("name", "")

	customersColl := database.GetCollection("customers")

	filter := bson.M{"isDeleted": false}

	if name != "" {
		filter["name"] = bson.M{"$regex": name, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * perPage

	cursor, err := customersColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(perPage)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customers.GetCustomerResDto{
			Status:  false,
			Message: "Failed to fetch customers: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := customers.GetCustomersPaginationResDto{
		Total:       0,
		PerPage:     perPage,
		CurrentPage: page,
		TotalPages:  0,
		Customers:   []customers.GetCustomersResponse{},
	}

	for cursor.Next(ctx) {
		var customer customers.GetCustomersResponse
		err := cursor.Decode(&customer)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customers.GetCustomerResDto{
				Status:  false,
				Message: "Failed to decode customers data: " + err.Error(),
			})
		}
		response.Customers = append(response.Customers, customer)
	}

	totalCount, err := customersColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customers.GetCustomerResDto{
			Status:  false,
			Message: "Failed to count customers: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	return c.Status(fiber.StatusOK).JSON(customers.GetCustomerResDto{
		Status:   true,
		Message:  "customers fetched successfully",
		Customer: response,
	})
}
