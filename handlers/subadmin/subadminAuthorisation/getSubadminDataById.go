package subadminAuth

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch subadmin By ID
// @Description Fetch subadmin By ID
// @Tags subadmin authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "subadmin ID"
// @Produce json
// @Success 200 {object} subadminAuthorization.GetSubadminResDto
// @Router /subadmin/get-info/{id} [get]
func FetchSubadminById(c *fiber.Ctx) error {
	// Get the subadmin ID from the URL parameter
	subadminId := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(subadminId)

	if err != nil {
		return c.Status(400).JSON(subadminAuthorization.GetSubadminResDto{
			Status:  false,
			Message: "invalid objectId " + err.Error(),
		})

	}

	// Get the subadmin collection
	subadminColl := database.GetCollection("subadmin")

	// Find the subadmin by ID
	var subadmin entity.SubadminEntity
	err = subadminColl.FindOne(ctx, bson.M{"_id": objId}).Decode(&subadmin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(subadminAuthorization.GetSubadminResDto{
				Status:  false,
				Message: "subadmin not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.GetSubadminResDto{
			Status:  false,
			Message: "Failed to fetch subadmin from MongoDB: " + err.Error(),
		})
	}

	// Convert subadmin to the response model
	subadminRes := subadminAuthorization.SubadminRes{
		Id:        subadmin.Id,
		Name:      subadmin.Name,
		Email:     subadmin.Email,
		Image:     subadmin.Image,
		Password:  subadmin.Password,
		CreatedAt: subadmin.CreatedAt,
		UpdatedAt: subadmin.UpdatedAt,
	}

	if subadmin.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(subadminAuthorization.GetSubadminResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	return c.Status(fiber.StatusOK).JSON(subadminAuthorization.GetSubadminResDto{
		Status:   true,
		Message:  "subadmin data retrieved successfully",
		Subadmin: &subadminRes,
	})
}
