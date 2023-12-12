package utils

// import (
// 	"context"
// 	"recovery_homefinder_backend/database"

// 	"github.com/aws/aws-sdk-go-v2/aws"
// 	"github.com/aws/aws-sdk-go-v2/service/ses"
// 	"github.com/aws/aws-sdk-go-v2/service/ses/types"
// )

// var (
// 	charSet = aws.String("UTF-8")
// 	sender  = aws.String("recoveryHomefinder@yopmail.com")
// 	subject = aws.String("Password for Subadmin")
// )

// func SendEmailForSubadmin(to string, subadminName string, link string, websiteUrl string) (*ses.SendEmailOutput, error) {
// 	sesClient := database.GetSesClient()

// 	input := &ses.SendEmailInput{
// 		Destination: &types.Destination{
// 			ToAddresses: []string{
// 				"recoveryHomefinder@yopmail.com",
// 			},
// 		},
// 		Message: &types.Message{
// 			Body: &types.Body{
// 				Html: &types.Content{
// 					Data:    PasswordEmailBodyHtml(to, subadminName, link, websiteUrl),
// 					Charset: charSet,
// 				},
// 				Text: &types.Content{
// 					Data:    PasswordEmailBodyText(to, subadminName, link, websiteUrl),
// 					Charset: charSet,
// 				},
// 			},
// 			Subject: &types.Content{
// 				Data:    subject,
// 				Charset: charSet,
// 			},
// 		},
// 		Source: sender,
// 	}

// 	return sesClient.SendEmail(context.Background(), input)
// }
