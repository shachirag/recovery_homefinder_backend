package subadminHandlers

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/subadmin"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch subadmin By ID
// @Description Fetch subadmin By ID
// @Tags subadmin in admin pannel
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "subadmin ID"
// @Produce json
// @Success 200 {object} subadmins.GetSubadminsResDto
// @Router /admin/get-subadmin/{id} [get]
func FetchSubadminId(c *fiber.Ctx) error {
	// Get the subadminId from the URL parameter
	subadminId := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(subadminId)

	if err != nil {
		return c.Status(400).JSON(subadmins.GetSubadminsResDto{
			Status:  false,
			Message: "invalid objectId " + err.Error(),
		})

	}

	// Get the subadmin collection
	subamdinColl := database.GetCollection("subadmin")

	// Find the subadmin by ID
	var subadmin entity.SubadminEntity
	err = subamdinColl.FindOne(ctx, bson.M{"_id": objId}).Decode(&subadmin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(subadmins.GetSubadminsResDto{
				Status:  false,
				Message: "subadmin not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminsResDto{
			Status:  false,
			Message: "Failed to fetch subadmin from MongoDB: " + err.Error(),
		})
	}

	// Convert subadmin to the response model (subadminRes)
	subadminRes := subadmins.SubadminRes{
		Id:          subadmin.Id,
		Name:        subadmin.Name,
		Email:       subadmin.Email,
		Image:       subadmin.Image,
		PhoneNumber: subadmins.PhoneNumber(subadmin.PhoneNumber),
		CreatedAt:   subadmin.CreatedAt,
		UpdatedAt:   subadmin.UpdatedAt,
		IsBlocked:   subadmin.IsBlocked,
	}

	return c.Status(fiber.StatusOK).JSON(subadmins.GetSubadminsResDto{
		Status:   true,
		Message:  "subadmin data retrieved successfully",
		Subadmin: subadminRes,
	})
}
