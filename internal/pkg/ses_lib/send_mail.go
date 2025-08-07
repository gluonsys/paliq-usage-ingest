package ses_lib

import (
	"bytes"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/service/ses"
	log "github.com/sirupsen/logrus"
	"gopkg.in/gomail.v2"
	"html/template"
	"io"
	"paliq-usage/internal/pkg/entities"
	"time"
)

func (s *SesClient) executeTemplate(name string, tpl string, data interface{}) (string, error) {
	buff := new(bytes.Buffer)
	t, err := template.New(name).Parse(tpl)
	if err != nil {
		return "", fmt.Errorf("%s: %s", name, err)
	}
	err = t.ExecuteTemplate(buff, name, data)
	if err != nil {
		return "", fmt.Errorf("%s: %s", name, err)
	}
	return buff.String(), nil
}

func (s *SesClient) executeWrapperTemplate(name string, tpl string, wrapper string, data interface{}, branding entities.EmailWrapper) (string, error) {
	content, err := s.executeTemplate(name, tpl, data)
	if err != nil {
		return "", err
	}
	branding.Content = content
	wrapped, err := s.executeTemplate(name+"_wrapper", wrapper, branding)
	if err != nil {
		return "", err
	}
	return wrapped, nil
}

func (s *SesClient) SendEmail(to []string, from string, tpl entities.EmailTemplate, data interface{}, branding entities.EmailWrapper) error {
	subject, err := s.executeWrapperTemplate(tpl.TemplateName+"_sub", tpl.SubjectTemplate, tpl.SubjectWrapperTemplate, data, branding)
	if err != nil {
		return err
	}
	htmlBody, err := s.executeWrapperTemplate(tpl.TemplateName+"_html", tpl.HtmlTemplate, tpl.HtmlWrapperTemplate, data, branding)
	if err != nil {
		return err
	}
	textBody, err := s.executeWrapperTemplate(tpl.TemplateName+"_text", tpl.TextTemplate, tpl.TextWrapperTemplate, data, branding)
	if err != nil {
		return err
	}

	toAddresses := make([]*string, len(to))
	for i, t := range to {
		toAddresses[i] = aws.String(t)
	}
	// Assemble the email.
	input := &ses.SendEmailInput{
		Destination: &ses.Destination{
			CcAddresses: []*string{},
			ToAddresses: toAddresses,
		},
		Message: &ses.Message{
			Body: &ses.Body{
				Html: &ses.Content{
					Charset: aws.String("UTF-8"),
					Data:    aws.String(htmlBody),
				},
				Text: &ses.Content{
					Charset: aws.String("UTF-8"),
					Data:    aws.String(textBody),
				},
			},
			Subject: &ses.Content{
				Charset: aws.String("UTF-8"),
				Data:    aws.String(subject),
			},
		},
		Source: aws.String(from),
	}

	// Attempt to send the email.
	_, err = s.client.SendEmail(input)

	// Display error messages if they occur.
	if err != nil {
		if aerr, ok := err.(awserr.Error); ok {
			switch aerr.Code() {
			case ses.ErrCodeMessageRejected:
				return fmt.Errorf("%s: %s", ses.ErrCodeMessageRejected, aerr.Error())
			case ses.ErrCodeMailFromDomainNotVerifiedException:
				return fmt.Errorf("%s: %s", ses.ErrCodeMailFromDomainNotVerifiedException, aerr.Error())
			case ses.ErrCodeConfigurationSetDoesNotExistException:
				return fmt.Errorf("%s: %s", ses.ErrCodeConfigurationSetDoesNotExistException, aerr.Error())
			default:
				return fmt.Errorf(aerr.Error())
			}
		} else {
			// Print the error, cast err to awserr.Error to get the Code and
			// Message from an error.
			return fmt.Errorf(err.Error())
		}
	}

	return nil
}

func (s *SesClient) SendRawEmail(to []string, from string, tpl entities.EmailTemplate, data interface{}, branding entities.EmailWrapper, attachments ...entities.EmailAttachment) error {
	subject, err := s.executeWrapperTemplate(tpl.TemplateName+"_sub", tpl.SubjectTemplate, tpl.SubjectWrapperTemplate, data, branding)
	if err != nil {
		return err
	}
	htmlBody, err := s.executeWrapperTemplate(tpl.TemplateName+"_html", tpl.HtmlTemplate, tpl.HtmlWrapperTemplate, data, branding)
	if err != nil {
		return err
	}
	textBody, err := s.executeWrapperTemplate(tpl.TemplateName+"_text", tpl.TextTemplate, tpl.TextWrapperTemplate, data, branding)
	if err != nil {
		return err
	}

	toAddresses := make([]*string, len(to))
	for i, t := range to {
		toAddresses[i] = aws.String(t)
	}
	// Assemble the email.
	msg := gomail.NewMessage()
	msg.SetHeader("From", from)
	msg.SetHeader("To", to...)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", htmlBody)
	msg.SetBody("text/plain", textBody)

	for _, attachment := range attachments {
		msg.Attach(attachment.Name, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := w.Write(attachment.Data)
			return err
		}))
	}

	var emailRaw bytes.Buffer
	_, err = msg.WriteTo(&emailRaw)
	if err != nil {
		return err
	}

	message := ses.RawMessage{Data: emailRaw.Bytes()}

	input := &ses.SendRawEmailInput{
		Destinations: toAddresses,
		RawMessage:   &message,
		Source:       aws.String(from),
	}

	// Attempt to send the email.
	time.Sleep(1 * time.Second)
	_, err = s.client.SendRawEmail(input)

	// Display error messages if they occur.
	if err != nil {
		if aerr, ok := err.(awserr.Error); ok {
			switch aerr.Code() {
			case ses.ErrCodeMessageRejected:
				return fmt.Errorf("%s: %s", ses.ErrCodeMessageRejected, aerr.Error())
			case ses.ErrCodeMailFromDomainNotVerifiedException:
				return fmt.Errorf("%s: %s", ses.ErrCodeMailFromDomainNotVerifiedException, aerr.Error())
			case ses.ErrCodeConfigurationSetDoesNotExistException:
				return fmt.Errorf("%s: %s", ses.ErrCodeConfigurationSetDoesNotExistException, aerr.Error())
			default:
				return fmt.Errorf(aerr.Error())
			}
		} else {
			// Print the error, cast err to awserr.Error to get the Code and
			// Message from an error.
			return fmt.Errorf(err.Error())
		}
	}
	log.Infof("Sent email template %s, data %v, to %v", tpl.TemplateName, data, to)

	return nil
}
