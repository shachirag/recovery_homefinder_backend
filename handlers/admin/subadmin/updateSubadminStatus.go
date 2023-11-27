package subadminHandlers

import (
	"net/http"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/customers"
	subadmins "recovery_homefinder_backend/dto/admin/subadmin"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update subadmin Blocked Status
// @Tags subadmin in admin pannel
// @Description Update subadmin Blocked Status (true or false)
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "subadmin ID"
// @Param isBlocked query bool true "Blocked status (true or false)"
// @Produce json
// @Success 200 {object} subadmins.UpdateSubadminStatusResDto
// @Router /admin/update-subadmin-status/{id} [put]
func UpdateSubadminBlockedStatus(c *fiber.Ctx) error {
	subadminID := c.Params("iD")
	isBlockedParam := c.Query("isBlocked")

	isBlocked, err := strconv.ParseBool(isBlockedParam)
	if err != nil {
		response := subadmins.UpdateSubadminStatusResDto{
			Status:  false,
			Message: "Invalid isBlocked parameter",
		}
		return c.Status(http.StatusBadRequest).JSON(response)
	}

	userObjectID, err := primitive.ObjectIDFromHex(subadminID)
	if err != nil {
		response := subadmins.UpdateSubadminStatusResDto{
			Status:  false,
			Message: "Invalid subadmin ID",
		}
		return c.Status(http.StatusBadRequest).JSON(response)
	}

	subadminColl := database.GetCollection("subadmin")

	filter := bson.M{"_id": userObjectID}

	update := bson.M{"$set": bson.M{"isBlocked": isBlocked}}

	result, err := subadminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		response := subadmins.UpdateSubadminStatusResDto{
			Status:  false,
			Message: "Failed to update subadmin blocked status: " + err.Error(),
		}
		return c.Status(http.StatusInternalServerError).JSON(response)
	}

	if result.ModifiedCount == 0 {
		response := subadmins.UpdateSubadminStatusResDto{
			Status:  false,
			Message: "subadmin not found ",
		}
		return c.Status(http.StatusBadRequest).JSON(response)
	}

	var actionMessage string
	if isBlocked {
		actionMessage = "Subadmin blocked successfully"
	} else {
		actionMessage = "Subadmin unblocked successfully"
	}

	response := customers.UpdateUserStatusResDto{
		Status:  true,
		Message: actionMessage,
	}

	return c.Status(http.StatusOK).JSON(response)
}
