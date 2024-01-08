package utils

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var subject7 = "Subadmin Password"

func SendPasswordTransactionalEmail(to string, subadminName string, link string, websiteUrl string) error {
	from := mail.NewEmail("Recovery Homefinder", "mail@recoveryhomefinder.com ")
	subject := subject7
	toEmail := mail.NewEmail("Recipient", to)
	plainTextContent := fmt.Sprintf("Use this Password for Login: %s", link)
	htmlContent := GeneratePasswordSubadminBodyEmail(to, subadminName, link, websiteUrl)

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
func GeneratePasswordSubadminBodyEmail(email string, subadminName string, otp string, websiteUrl string) string {
	htmlContent := `
	<!DOCTYPE html>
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
                <h2>Welcome as Sub-admin in Recovery Homefinder</h2>
            </td>
        </tr>
        <tr>
            <td colspan="2" style="padding: 15px;">
                <p>Dear [Subadmin_Name],</p>
                <p>I hope this email finds you well. We are delighted to inform you that you have been appointed as a
                    Sub-Admin for Recovery Homefinder
                </p>
                <p><B>Login Credentials:</B></p>
                <p>1 Email:
                    <a href="">[Email]</a>
                </p>
                <p>2 Temporary Password: <b>[Password]</b></p>
                <p>URL:
                    <a href="[Website_Url]">[Website_Url]</a></p>
                <p>First Steps:<br>
                    1 Login using the provided credentials.<br>
                    2 Change your password to something secure immediately.<br>
                    3 Familiarize yourself with your responsibilities and team members.<br>
                </p>
                <p>Best Regards,<br> <b>Admin</b></p>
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

</html>
	`
	htmlContent = strings.ReplaceAll(htmlContent, "[Subadmin_Name]", subadminName)
	htmlContent = strings.ReplaceAll(htmlContent, "[App_Url]", os.Getenv("S3_BUCKET_URL"))
	htmlContent = strings.ReplaceAll(htmlContent, "[Email]", email)
	htmlContent = strings.ReplaceAll(htmlContent, "[Password]", otp)
	htmlContent = strings.ReplaceAll(htmlContent, "[Website_Url]", websiteUrl)

	return htmlContent
}
