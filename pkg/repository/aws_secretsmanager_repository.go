package repository

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// AWSSecretsManagerClientInterface interface for AWS Secrets Manager operations
type AWSSecretsManagerClientInterface interface {
	// GetSecretValue retrieves the value of a secret from AWS Secrets Manager
	GetSecretValue(_ context.Context, _ *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
}

// AWSSecretsManagerRepository struct.
type AWSSecretsManagerRepository struct {
	Client AWSSecretsManagerClientInterface
}

// NewAWSSecretsManagerRepository returns AWSSecretsManagerRepository instance.
func NewAWSSecretsManagerRepository(c *secretsmanager.Client) *AWSSecretsManagerRepository {
	return &AWSSecretsManagerRepository{
		Client: c,
	}
}

// NewAWSSecretsManagerRepositoryWithInterface returns AWSSecretsManagerRepository instance with interface (for testing).
func NewAWSSecretsManagerRepositoryWithInterface(c AWSSecretsManagerClientInterface) *AWSSecretsManagerRepository {
	return &AWSSecretsManagerRepository{Client: c}
}

// GetSecretString gets a secret from secretsmanager. A binary secret is returned as its raw bytes.
func (r *AWSSecretsManagerRepository) GetSecretString(ctx context.Context, secretName string) (string, error) {
	result, err := r.Client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
		// VersionStage defaults to AWSCURRENT if unspecified
		VersionStage: aws.String("AWSCURRENT"),
	})
	if err != nil {
		return "", fmt.Errorf("secretsmanager GetSecretValue: %w", err)
	}
	if result.SecretString != nil { // pragma: allowlist-secret
		return *result.SecretString, nil
	}
	// The SDK has already base64-decoded SecretBinary.
	return string(result.SecretBinary), nil
}
