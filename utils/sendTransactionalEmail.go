package utils

import (
	"fmt"
	"log"
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var subject4 = "OTP to Reset Your Password"

func SendTransactionalEmail(to string, otp string) error {
	from := mail.NewEmail("Recovery Homefinder", "mail@recoveryhomefinder.com ")
	subject := subject4
	toEmail := mail.NewEmail("Recipient", to)
	plainTextContent := fmt.Sprintf("Use this OTP to reset your password: %s", otp)
	htmlContent := GeneratePasswordLoginBodyEmail(otp)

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
func GeneratePasswordLoginBodyEmail(otp string) string {
	htmlContent := fmt.Sprintf(`
	<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
	<html xmlns="http://www.w3.org/1999/xhtml">
		<head>
			<meta http-equiv="Content-Type" content="text/html; charset=utf-8">
			<meta name="viewport" content="width=device-width, initial-scale=1.0">
			<title>Reset your password and login</title>
			<!--[if mso]><style type="text/css">body, table, td, a { font-family: Arial, Helvetica, sans-serif !important; }</style><![endif]-->
		</head>
		<body style="font-family: Helvetica, Arial, sans-serif; margin: 0px; padding: 0px; background-color: #ffffff;">
			<table role="presentation"
				style="width: 100%%; border-collapse: collapse; border: 0px; border-spacing: 0px; font-family: Arial, Helvetica, sans-serif; background-color: rgb(255, 255, 255);">
				<tbody>
					<tr>
						<td align="center" style="padding: 1rem 2rem; vertical-align: top; width: 100%%;">
							<table role="presentation" style="max-width: 600px; border-collapse: collapse; border: 0px; border-spacing: 0px; text-align: left;">
								<tbody>
									<tr>
										<td style="padding: 40px 0px 0px;">
											<div style="text-align: center;">
												<div style="padding-bottom: 20px;"><img src="%v/homeFinderLogo/recoveryHomefinderLogo.png" alt="recoveryHome" style="width: 100px;"></div>
											</div>
											<div style="padding: 20px; background-color: rgb(237, 237, 237);">
												<div style="color: rgb(19, 17, 18); text-align: center;">
													<h3>Reset Password</h3>
													<p style="padding-bottom: 16px">Please use the 6-digit OTP below to reset password.</p>
													<center style="padding-top: 8px; padding-bottom: 20px;"><strong style="font-size: 170%%;">%v</strong></center>
	
													<p style="padding-bottom: 16px">If you didn’t request this, you can ignore this email.</p>
	
													<p style="padding-bottom: 16px">Thanks,<br><em><strong>Recovery Homefinder</strong></em></p>
												</div>
											</div>
											<div style="padding-top: 20px; color: rgb(254, 98, 98); text-align: center;">
												<p style="padding-bottom: 16px">Made with ♥ in UK</p>
											</div>
										</td>
									</tr>
								</tbody>
							</table>
						</td>
					</tr>
				</tbody>
			</table>
		</body>
	</html>
	`, os.Getenv("S3_BUCKET_URL"), otp)

	return htmlContent
}
