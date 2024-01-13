package customerAuthentication

import (
	"net/http"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/customers"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary delete account
// @Tags customer authorization
// @Description delete account
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "customer ID"
// @Produce json
// @Success 200 {object} customers.UpdateUserStatusResDto
// @Router /customer/delete-account/{id} [put]
func DeleteAccount(c *fiber.Ctx) error {
	customerID := c.Params("id")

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

	update := bson.M{"$set": bson.M{"isDeleted": true}}

	_, err = customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		response := customers.UpdateUserStatusResDto{
			Status:  false,
			Message: "Failed to delete account status: " + err.Error(),
		}
		return c.Status(http.StatusInternalServerError).JSON(response)
	}

	response := customers.UpdateUserStatusResDto{
		Status:  true,
		Message: "Account deleted successfully",
	}

	return c.Status(http.StatusOK).JSON(response)
}
