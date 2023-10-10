package adminAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch Admin By ID
// @Description Fetch Admin By ID
// @Tags admin authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "Admin ID"
// @Produce json
// @Success 200 {object} adminAuth.GetAdminResDto
// @Router /admin/get-admin-data/{id} [get]
func FetchAdminById(c *fiber.Ctx) error {
	// Get the admin ID from the URL parameter
	adminId := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(adminId)

	if err != nil {
		return c.Status(400).JSON(adminAuth.GetAdminResDto{
			Status:  false,
			Message: "invalid objectId " + err.Error(),
		})

	}

	// Get the admin collection
	adminColl := database.GetCollection("admin")

	// Find the admin by ID
	var admin entity.AdminEntity
	err = adminColl.FindOne(ctx, bson.M{"_id": objId}).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(adminAuth.GetAdminResDto{
				Status:  false,
				Message: "admin not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.GetAdminResDto{
			Status:  false,
			Message: "Failed to fetch admin from MongoDB: " + err.Error(),
		})
	}

	// Convert admin to the response model (AdminRes)
	adminRes := adminAuth.AdminRes{
		Id:        admin.Id,
		Name:      admin.Name,
		Email:     admin.Email,
		Image:     admin.Image,
		Password:  admin.Password,
		CreatedAt: admin.CreatedAt,
		UpdatedAt: admin.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.GetAdminResDto{
		Status:  true,
		Message: "Admin data retrieved successfully",
		Admin:   adminRes,
	})
}
