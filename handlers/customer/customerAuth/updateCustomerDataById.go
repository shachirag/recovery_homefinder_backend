package customerAuthentication

import (
	"fmt"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update customer
// @Description Update customer
// @Tags customer authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "customer ID"
// @Param customer formData customerAuth.UpdateCustomerReqDto true "Update data of customer"
// @Param newCustomerImage formData file false "customer profile image"
// @Produce json
// @Success 200 {object} customerAuth.UpdateCustomerResDto
// @Router /customer/update-customer-data/{id} [put]
func UpdateCustomer(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("customers")
		// Retrieve the updated customer data from MongoDB
		customer entity.CustomerEntity
		data     customerAuth.UpdateCustomerReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Check if the customer ID is provided in the request
	customerID := c.Params("id")
	if customerID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "customer ID is missing in the request",
		})
	}

	// Find the customer document in MongoDB based on the provided customer ID
	objID, err := primitive.ObjectIDFromHex(customerID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	// Find the customer document in MongoDB
	filter := bson.M{"_id": objID}
	result := customerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "internal server error " + err.Error(),
		})
	}

	// Decode the customer data
	err = result.Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	// Check if the user is blocked
	if customer.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	formFile, err := c.FormFile("newCustomerImage")
	var imageURL string
	if err != nil {
		imageURL = data.Image
	} else {
		// New image uploaded
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("customer/%v-profilepic%s", id.Hex(),formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	// Update the admin document with new data
	update := bson.M{
		"$set": bson.M{
			"name":  data.Name,
			"email": data.Email,
			"phoneNumber": bson.M{
				"dialCode": data.DialCode,
				"number":   data.PhoneNumber,
			},
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	// Execute the update operation
	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to update customer data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "customer not found",
		})
	}

	err = result.Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to decode updated customer data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UpdateCustomerResDto{
		Status:  true,
		Message: "customer data updated successfully",
	})
}
