package repository

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

// AWSSESClientInterface defines the interface for SES client operations
type AWSSESClientInterface interface {
	// SendBulkEmail sends bulk emails using Amazon SES
	SendBulkEmail(_ context.Context, _ *sesv2.SendBulkEmailInput, _ ...func(*sesv2.Options)) (*sesv2.SendBulkEmailOutput, error)
	// SendEmail sends an email using Amazon SES
	SendEmail(_ context.Context, _ *sesv2.SendEmailInput, _ ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error)
}

// AWSSESRepository struct.
type AWSSESRepository struct {
	Client               AWSSESClientInterface
	configurationSetName *string
}

// NewAWSSESRepository returns AWSSESRepository instance.
func NewAWSSESRepository(c *sesv2.Client, configurationSetName *string) *AWSSESRepository {
	return &AWSSESRepository{
		Client:               c,
		configurationSetName: configurationSetName,
	}
}

// NewAWSSESRepositoryWithInterface returns AWSSESRepository instance with interface (for testing).
func NewAWSSESRepositoryWithInterface(c AWSSESClientInterface, configurationSetName *string) *AWSSESRepository {
	return &AWSSESRepository{
		Client:               c,
		configurationSetName: configurationSetName,
	}
}

// SendBulkEmail sends bulk emails without a template name.
// SES needs a template: use SendBulkTemplateEmail to name one.
// Note: One or more Destination objects. All of the recipients in a Destination receive the same version of the email.
// You can specify up to 50 Destination objects within a Destinations array.
func (r *AWSSESRepository) SendBulkEmail(ctx context.Context, from string, replyTo []string, defaultTemplateData string, bulkEmailEntries []types.BulkEmailEntry) (*sesv2.SendBulkEmailOutput, error) {
	return r.sendBulk(ctx, from, replyTo, &types.Template{TemplateData: aws.String(defaultTemplateData)}, bulkEmailEntries) //nolint:wrapcheck // already wrapped in this package
}

// SendBulkTemplateEmail sends bulk emails with the SES template named templateName.
// The limits of SendBulkEmail apply.
func (r *AWSSESRepository) SendBulkTemplateEmail(ctx context.Context, from string, replyTo []string, templateName, defaultTemplateData string, bulkEmailEntries []types.BulkEmailEntry) (*sesv2.SendBulkEmailOutput, error) {
	return r.sendBulk(ctx, from, replyTo, &types.Template{ //nolint:wrapcheck // already wrapped in this package
		TemplateName: aws.String(templateName),
		TemplateData: aws.String(defaultTemplateData),
	}, bulkEmailEntries)
}

// SendEmail sends email.
func (r *AWSSESRepository) SendEmail(ctx context.Context, from string, to, replyTo []string, subject, contentText, contentHTML string) (*sesv2.SendEmailOutput, error) {
	res, err := r.sendSimpleEmail(ctx, from, to, replyTo, subject, &types.Body{
		Text: utf8Content(contentText),
		Html: utf8Content(contentHTML),
	})
	if err != nil {
		return nil, fmt.Errorf("ses SendEmail: %w", err)
	}
	return res, nil
}

// SendHTMLEmail sends HTML email.
func (r *AWSSESRepository) SendHTMLEmail(ctx context.Context, from string, to, replyTo []string, subject, content string) (*sesv2.SendEmailOutput, error) {
	res, err := r.sendSimpleEmail(ctx, from, to, replyTo, subject, &types.Body{Html: utf8Content(content)})
	if err != nil {
		return nil, fmt.Errorf("ses SendHTMLEmail: %w", err)
	}
	return res, nil
}

// SendTextEmail sends text email.
func (r *AWSSESRepository) SendTextEmail(ctx context.Context, from string, to, replyTo []string, subject, content string) (*sesv2.SendEmailOutput, error) {
	res, err := r.sendSimpleEmail(ctx, from, to, replyTo, subject, &types.Body{Text: utf8Content(content)})
	if err != nil {
		return nil, fmt.Errorf("ses SendTextEmail: %w", err)
	}
	return res, nil
}

// sendBulk sends bulk emails with the given default template.
func (r *AWSSESRepository) sendBulk(ctx context.Context, from string, replyTo []string, template *types.Template, bulkEmailEntries []types.BulkEmailEntry) (*sesv2.SendBulkEmailOutput, error) {
	res, err := r.Client.SendBulkEmail(ctx, &sesv2.SendBulkEmailInput{
		ConfigurationSetName: r.configurationSetName,
		FromEmailAddress:     aws.String(from),
		ReplyToAddresses:     replyTo,
		DefaultContent:       &types.BulkEmailContent{Template: template},
		BulkEmailEntries:     bulkEmailEntries,
	})
	if err != nil {
		return nil, fmt.Errorf("ses SendBulkEmail: %w", err)
	}
	return res, nil
}

// sendSimpleEmail sends a simple (non-template) email with the given body.
// The returned error is not wrapped: callers add their own operation name.
func (r *AWSSESRepository) sendSimpleEmail(ctx context.Context, from string, to, replyTo []string, subject string, body *types.Body) (*sesv2.SendEmailOutput, error) {
	// nolint: wrapcheck
	return r.Client.SendEmail(ctx, &sesv2.SendEmailInput{
		ConfigurationSetName: r.configurationSetName,
		FromEmailAddress:     aws.String(from),
		Destination: &types.Destination{
			ToAddresses: to,
		},
		ReplyToAddresses: replyTo,
		Content: &types.EmailContent{
			Simple: &types.Message{
				Body:    body,
				Subject: utf8Content(subject),
			},
		},
	})
}

// utf8Content returns SES content encoded as UTF-8.
func utf8Content(data string) *types.Content {
	return &types.Content{
		Charset: aws.String("UTF-8"),
		Data:    aws.String(data),
	}
}
