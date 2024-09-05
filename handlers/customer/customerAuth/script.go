package customerAuthentication

import (
	"log"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/entity"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func ConvertEmailsToLowerCase(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("subadmin")
	)

	cursor, err := customerColl.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch customers: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var customer entity.CustomerEntity
		err := cursor.Decode(&customer)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "failed" + err.Error(),
			})
		}

		lowercaseEmail := strings.ToLower(customer.Email)
		if customer.Email != lowercaseEmail {
			_, err := customerColl.UpdateOne(ctx, bson.M{"_id": customer.Id}, bson.M{
				"$set": bson.M{"email": lowercaseEmail},
			})
			if err != nil {
				log.Println("Error updating customer email:", err)
				continue
			}
		}
	}

	if err := cursor.Err(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Cursor error: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Successfully updated customer emails to lowercase.",
	})
}
