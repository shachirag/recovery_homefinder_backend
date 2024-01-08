package utils

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var subject4 = "OTP to Reset Your Password"

func SendTransactionalEmail(to string, name string, otp string) error {
	from := mail.NewEmail("Recovery Homefinder", "mail@recoveryhomefinder.com ")
	subject := subject4
	toEmail := mail.NewEmail("Recipient", to)
	plainTextContent := fmt.Sprintf("Use this OTP to reset your password: %s", otp)
	htmlContent := GeneratePasswordLoginBodyEmail(name, otp)

	message := mail.NewSingleEmail(from, subject, toEmail, plainTextContent, htmlContent)
	client := sendgrid.NewSendClient(os.Getenv("SENDGRID_API_KEY"))

	_, err := client.Send(message)
	if err != nil {
		log.Println(err)
		return err
	}

	// fmt.Println(response.StatusCode)
	// fmt.Println(response.Body)
	// fmt.Println(response.Headers)

	return nil
}

// GeneratePasswordResetEmail generates an HTML email body for password reset with CSS
func GeneratePasswordLoginBodyEmail(name string, otp string) string {
	fmt.Print("abcde")
	htmlContent := `<!DOCTYPE html>
	<html lang="en">
	
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<title></title>
		<style>
			body {
				font-family: Arial, sans-serif;
				line-height: 1.6;
				margin: 0;
				padding: 0;
			}
	
			table {
				width: 100%;
				max-width: 600px;
				margin: 0 auto;
			}
	
			th,
			td {
				padding: 10px;
				text-align: left;
				border-bottom: 1px solid #ddd;
			}
	
			th {
				background-color: #4CAF50;
				color: white;
			}
		</style>
	</head>
	
	<body>
		<table>
			<tr>
			<th colspan="2" style="text-align: left; padding: 15px; background-color: #fff; color: white;">
			<a href="#" style="display: flex; font-size: 16px; color: #333; text-decoration:none;"><img src="[App_Url]/homeFinderLogo/recoveryHomefinderLogo.png" alt="recoveryHome" style="width:100px;"><span style="dislay:Inline-block; padding-top:20px;">recoveryHome</span></a>
		</th>
			</tr>
			<tr>
				<td style="border: none;">
					<h2>Subject: Password Reset Request for Your Recovery Homefinder Account</h2>
				</td>
			</tr>
			<tr>
				<td colspan="2" style="padding: 15px;">
					<p>Dear [User's Name],</p>
			
					<p>For your security, we are issuing a new OTP for authentication:</p>
					<p><b>OTP: [Your OTP Code]</b>
					</p>
					<p>If you did not request this password reset or if you have any concerns about the security of your
						account, please contact our support team immediately at at Support@recoveryhomefinder.com.
					</p>
					<p>Please note that the provided OTP is valid for a limited time and can only be used once. If you do
						not use it within the specified timeframe, you will need to request a new OTP. </p>
					<p>Thank you for using Recovery Homefinder.</p>
					<p>Best Regards,<br> The Recovery Homefinder Team</p>
				</td>
			</tr>
			<tr>
				<td colspan="2" style="text-align: center; padding: 15px; background-color: #f4f4f4;">
					<p>This is a notification email from <b>Recovery Home Finder Team</b>. Please do not reply to this
						email.</p>
				</td>
			</tr>
		</table>
	</body>
	
	</html>`
	htmlContent = strings.ReplaceAll(htmlContent, "[User's Name]", name)
	htmlContent = strings.ReplaceAll(htmlContent, "[Your OTP Code]", otp)
	htmlContent = strings.ReplaceAll(htmlContent, "[App_Url]", os.Getenv("S3_BUCKET_URL"))
	return htmlContent
}
