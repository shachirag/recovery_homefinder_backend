package customersHandlers

import (
	"log"
	"net/http"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/customers"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update User Blocked Status
// @Tags customers in admin pannel
// @Description Update User Blocked Status (true or false)
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "customer ID"
// @Param isBlocked query bool true "Blocked status (true or false)"
// @Produce json
// @Success 200 {object} customers.UpdateUserStatusResDto
// @Router /admin/update-user-status/{id} [put]
func UpdateUserBlockedStatus(c *fiber.Ctx) error {
	customerID := c.Params("id")
	isBlockedParam := c.Query("isBlocked")

	isBlocked, err := strconv.ParseBool(isBlockedParam)
	if err != nil {
		response := customers.UpdateUserStatusResDto{
			Status:  false,
			Message: "Invalid isBlocked parameter",
		}
		return c.Status(http.StatusBadRequest).JSON(response)
	}

	userObjectID, err := primitive.ObjectIDFromHex(customerID)
	if err != nil {
		response := customers.UpdateUserStatusResDto{
			Status:  false,
			Message: "Invalid user ID",
		}
		return c.Status(http.StatusBadRequest).JSON(response)
	}

	customerColl := database.GetCollection("customers")

	filter := bson.M{"_id": userObjectID}

	update := bson.M{"$set": bson.M{"isBlocked": isBlocked}}
	// Logging filter and update statements

	_, err = customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		log.Printf("Failed to update customer blocked status: %v", err)
		response := customers.UpdateUserStatusResDto{
			Status:  false,
			Message: "Failed to update customer blocked status: " + err.Error(),
		}
		return c.Status(http.StatusInternalServerError).JSON(response)
	}

	var actionMessage string
	if isBlocked {
		actionMessage = "User blocked successfully"
	} else {
		actionMessage = "User unblocked successfully"
	}

	response := customers.UpdateUserStatusResDto{
		Status:  true,
		Message: actionMessage,
	}

	return c.Status(http.StatusOK).JSON(response)
}
