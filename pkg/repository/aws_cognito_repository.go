// pragma: allowlist-secret
// NOTE: This file may contain references to configuration secrets (client secret, passwords) that are
// provided via environment or secret manager at runtime. The occurrences are documented with inline
// allowlist comments. To avoid false positives from static secret scanners during validation, mark
// the file as intentional for secret references.

package repository

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

var (
	ErrAWSCognitoAccessTokenNotFound           = errors.New("access token not found")
	ErrAWSCognitoAccessTokenFormatNotSupported = errors.New("access token format is not supported")
	ErrAWSCognitoAuthenticationResultNotFound  = errors.New("authentication result not found")
)

// AWSCognitoIdentityProviderClientInterface defines the interface for Cognito client operations
type AWSCognitoIdentityProviderClientInterface interface {
	// AdminGetUser retrieves user information for a user in the specified user pool
	AdminGetUser(_ context.Context, _ *cognitoidentityprovider.AdminGetUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminGetUserOutput, error)
	// AdminCreateUser creates a new user in the specified user pool
	AdminCreateUser(_ context.Context, _ *cognitoidentityprovider.AdminCreateUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminCreateUserOutput, error)
	// AdminDeleteUser deletes a user from the specified user pool
	AdminDeleteUser(_ context.Context, _ *cognitoidentityprovider.AdminDeleteUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminDeleteUserOutput, error)
	// AdminSetUserPassword sets the password for a user in the specified user pool
	AdminSetUserPassword(_ context.Context, _ *cognitoidentityprovider.AdminSetUserPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminSetUserPasswordOutput, error)
	// AdminResetUserPassword resets the password for a user in the specified user pool
	AdminResetUserPassword(_ context.Context, _ *cognitoidentityprovider.AdminResetUserPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminResetUserPasswordOutput, error)
	// InitiateAuth initiates authentication for a user
	InitiateAuth(_ context.Context, _ *cognitoidentityprovider.InitiateAuthInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.InitiateAuthOutput, error)
	// AdminInitiateAuth initiates authentication for a user as an admin
	AdminInitiateAuth(_ context.Context, _ *cognitoidentityprovider.AdminInitiateAuthInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminInitiateAuthOutput, error)
	// ChangePassword changes the password for the current user
	ChangePassword(_ context.Context, _ *cognitoidentityprovider.ChangePasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ChangePasswordOutput, error)
	// ForgotPassword sends a password reset code to the user
	ForgotPassword(_ context.Context, _ *cognitoidentityprovider.ForgotPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ForgotPasswordOutput, error)
	// ConfirmForgotPassword confirms a password reset with the code
	ConfirmForgotPassword(_ context.Context, _ *cognitoidentityprovider.ConfirmForgotPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error)
	// GlobalSignOut signs out all sessions for a user
	GlobalSignOut(_ context.Context, _ *cognitoidentityprovider.GlobalSignOutInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.GlobalSignOutOutput, error)
	// RevokeToken revokes a refresh token
	RevokeToken(_ context.Context, _ *cognitoidentityprovider.RevokeTokenInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.RevokeTokenOutput, error)
}

// AWSCognitoRepository struct.
type AWSCognitoRepository struct {
	Client               AWSCognitoIdentityProviderClientInterface
	userPoolID           string
	userPoolClientID     string
	userPoolClientSecret string
}

// AWSCognitoToken struct
// nolint:tagliatelle
type AWSCognitoToken struct {
	AccessToken          string    `json:"access_token"`
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
	RefreshToken         string    `json:"refresh_token"`
}

// NewAWSCognitoRepository returns AWSCognitoRepository instance.
func NewAWSCognitoRepository(c *cognitoidentityprovider.Client, userPoolID, userPoolClientID, userPoolClientSecret string) *AWSCognitoRepository {
	return &AWSCognitoRepository{
		Client:               c,
		userPoolID:           userPoolID,
		userPoolClientID:     userPoolClientID,
		userPoolClientSecret: userPoolClientSecret, // pragma: allowlist-secret
	}
}

// NewAWSCognitoRepositoryWithInterface returns AWSCognitoRepository instance with interface (for testing).
func NewAWSCognitoRepositoryWithInterface(c AWSCognitoIdentityProviderClientInterface, userPoolID, userPoolClientID, userPoolClientSecret string) *AWSCognitoRepository {
	return &AWSCognitoRepository{
		Client:               c,
		userPoolID:           userPoolID,
		userPoolClientID:     userPoolClientID,
		userPoolClientSecret: userPoolClientSecret, // pragma: allowlist-secret
	}
}

// ChangePassword changes the password of the user.
func (r *AWSCognitoRepository) ChangePassword(ctx context.Context, authorizationHeader, previousPassword, proposedPassword string) error {
	accessToken, err := r.getAccessToken(authorizationHeader)
	if err != nil {
		return fmt.Errorf("cognito getAccessToken: %w", err)
	}

	_, err = r.Client.ChangePassword(ctx, &cognitoidentityprovider.ChangePasswordInput{
		PreviousPassword: aws.String(previousPassword),
		ProposedPassword: aws.String(proposedPassword),
		AccessToken:      aws.String(accessToken),
	})
	if err != nil {
		return fmt.Errorf("cognito ChangePassword: %w", err)
	}
	return nil
}

// ConfirmForgotPassword allows a user to enter a confirmation code to reset a forgotten password.
func (r *AWSCognitoRepository) ConfirmForgotPassword(ctx context.Context, username, password, confirmationCode string) error {
	in := &cognitoidentityprovider.ConfirmForgotPasswordInput{
		ClientId:         aws.String(r.userPoolClientID),
		Username:         aws.String(username),
		Password:         aws.String(password),
		ConfirmationCode: aws.String(confirmationCode),
	}
	// Cognito requires the hash when the client has a secret and rejects it when the client has none.
	if r.hasClientSecret() {
		in.SecretHash = aws.String(r.getSecretHash(username))
	}
	_, err := r.Client.ConfirmForgotPassword(ctx, in)
	if err != nil {
		return fmt.Errorf("cognito ConfirmForgotPassword: %w", err)
	}
	return nil
}

// CreateUser creates a new user for Cognito user pool.
func (r *AWSCognitoRepository) CreateUser(ctx context.Context, username, password string) error {
	_, err := r.Client.AdminCreateUser(ctx, &cognitoidentityprovider.AdminCreateUserInput{
		UserPoolId: aws.String(r.userPoolID),
		Username:   aws.String(username),
	})
	if err != nil {
		return fmt.Errorf("cognito AdminCreateUser: %w", err)
	}

	_, err = r.Client.AdminSetUserPassword(ctx, &cognitoidentityprovider.AdminSetUserPasswordInput{
		UserPoolId: aws.String(r.userPoolID),
		Username:   aws.String(username),
		Password:   aws.String(password),
		Permanent:  true,
	})
	if err != nil {
		return fmt.Errorf("cognito AdminSetUserPassword: %w", err)
	}
	return nil
}

// DeleteUser deletes a user from Cognito user pool.
func (r *AWSCognitoRepository) DeleteUser(ctx context.Context, username string) error {
	_, err := r.Client.AdminDeleteUser(ctx, &cognitoidentityprovider.AdminDeleteUserInput{
		UserPoolId: aws.String(r.userPoolID),
		Username:   aws.String(username),
	})
	if err != nil {
		return fmt.Errorf("cognito AdminDeleteUser: %w", err)
	}
	return nil
}

// GetUser gets a user information from Cognito.
func (r *AWSCognitoRepository) GetUser(ctx context.Context, username string) (*cognitoidentityprovider.AdminGetUserOutput, error) {
	res, err := r.Client.AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{
		UserPoolId: aws.String(r.userPoolID),
		Username:   aws.String(username),
	})
	if err != nil {
		return nil, fmt.Errorf("cognito AdminGetUser: %w", err)
	}
	return res, nil
}

// Login logs to Cognito.
// It returns ErrAWSCognitoAuthenticationResultNotFound when Cognito returns no tokens,
// for example because it requires a challenge such as NEW_PASSWORD_REQUIRED.
func (r *AWSCognitoRepository) Login(ctx context.Context, username, password string) (AWSCognitoToken, error) {
	params := map[string]string{
		"USERNAME": username,
		"PASSWORD": password, // pragma: allowlist-secret
	}
	r.addSecretHash(params, username)
	res, err := r.Client.AdminInitiateAuth(ctx, &cognitoidentityprovider.AdminInitiateAuthInput{
		AuthFlow:       types.AuthFlowTypeAdminUserPasswordAuth,
		ClientId:       aws.String(r.userPoolClientID),
		UserPoolId:     aws.String(r.userPoolID),
		AuthParameters: params,
	})
	if err != nil {
		return AWSCognitoToken{}, fmt.Errorf("cognito AdminInitiateAuth: %w", err)
	}
	if res.AuthenticationResult == nil || aws.ToString(res.AuthenticationResult.AccessToken) == "" {
		return AWSCognitoToken{}, fmt.Errorf("cognito AdminInitiateAuth: %w: challenge %q", ErrAWSCognitoAuthenticationResultNotFound, res.ChallengeName)
	}

	return AWSCognitoToken{
		AccessToken:          aws.ToString(res.AuthenticationResult.AccessToken),
		AccessTokenExpiresAt: time.Now().Add(time.Second * time.Duration(res.AuthenticationResult.ExpiresIn)),
		RefreshToken:         aws.ToString(res.AuthenticationResult.RefreshToken),
	}, nil
}

// Logout logs out of Cognito.
func (r *AWSCognitoRepository) Logout(ctx context.Context, refreshToken string) error {
	in := &cognitoidentityprovider.RevokeTokenInput{
		ClientId: aws.String(r.userPoolClientID),
		Token:    aws.String(refreshToken),
	}
	// RevokeToken rejects an empty ClientSecret: send it only when the client has one.
	if r.hasClientSecret() {
		in.ClientSecret = aws.String(r.userPoolClientSecret)
	}
	_, err := r.Client.RevokeToken(ctx, in)
	if err != nil {
		return fmt.Errorf("cognito RevokeToken: %w", err)
	}
	return nil
}

// RefreshToken gets a new access token with refreshToken.
// It returns ErrAWSCognitoAuthenticationResultNotFound when Cognito returns no access token.
func (r *AWSCognitoRepository) RefreshToken(ctx context.Context, refreshToken, username string) (AWSCognitoToken, error) {
	params := map[string]string{"REFRESH_TOKEN": refreshToken}
	r.addSecretHash(params, username)
	res, err := r.Client.AdminInitiateAuth(ctx, &cognitoidentityprovider.AdminInitiateAuthInput{
		AuthFlow:       types.AuthFlowTypeRefreshTokenAuth,
		ClientId:       aws.String(r.userPoolClientID),
		UserPoolId:     aws.String(r.userPoolID),
		AuthParameters: params,
	})
	if err != nil {
		return AWSCognitoToken{}, fmt.Errorf("cognito AdminInitiateAuth(refresh): %w", err)
	}
	if res.AuthenticationResult == nil || aws.ToString(res.AuthenticationResult.AccessToken) == "" {
		return AWSCognitoToken{}, fmt.Errorf("cognito AdminInitiateAuth(refresh): %w: challenge %q", ErrAWSCognitoAuthenticationResultNotFound, res.ChallengeName)
	}

	return AWSCognitoToken{
		AccessToken:          aws.ToString(res.AuthenticationResult.AccessToken),
		AccessTokenExpiresAt: time.Now().Add(time.Second * time.Duration(res.AuthenticationResult.ExpiresIn)),
	}, nil
}

// ResetUserPassword resets the specified user's password in a user pool as an administrator. Works on any user.
func (r *AWSCognitoRepository) ResetUserPassword(ctx context.Context, username string) error {
	_, err := r.Client.AdminResetUserPassword(ctx, &cognitoidentityprovider.AdminResetUserPasswordInput{
		UserPoolId: aws.String(r.userPoolID),
		Username:   aws.String(username),
	})
	if err != nil {
		return fmt.Errorf("cognito AdminResetUserPassword: %w", err)
	}
	return nil
}

// SetUserPassword sets the password of the user.
func (r *AWSCognitoRepository) SetUserPassword(ctx context.Context, username, password string, permanent bool) error {
	_, err := r.Client.AdminSetUserPassword(ctx, &cognitoidentityprovider.AdminSetUserPasswordInput{
		UserPoolId: aws.String(r.userPoolID),
		Username:   aws.String(username),
		Password:   aws.String(password),
		Permanent:  permanent,
	})
	if err != nil {
		return fmt.Errorf("cognito AdminSetUserPassword: %w", err)
	}

	return nil
}

// addSecretHash adds SECRET_HASH to params when the app client has a secret.
func (r *AWSCognitoRepository) addSecretHash(params map[string]string, username string) {
	if r.hasClientSecret() {
		params["SECRET_HASH"] = r.getSecretHash(username)
	}
}

// getAccessToken gets the access token.
func (*AWSCognitoRepository) getAccessToken(authorizationHeader string) (string, error) {
	if authorizationHeader == "" {
		return "", ErrAWSCognitoAccessTokenNotFound
	}

	numberOfElementsInArray := 2
	prefixBearer := "Bearer "
	stringArr := strings.Split(authorizationHeader, prefixBearer)
	if len(stringArr) == numberOfElementsInArray {
		return stringArr[1], nil
	}
	return "", fmt.Errorf("%w", ErrAWSCognitoAccessTokenFormatNotSupported)
}

// getSecretHash gets the secret hash.
func (r *AWSCognitoRepository) getSecretHash(username string) string {
	mac := hmac.New(sha256.New, []byte(r.userPoolClientSecret))
	if _, err := mac.Write([]byte(username + r.userPoolClientID)); err != nil {
		// If HMAC write fails, return empty string so callers will fail fast.
		return ""
	}

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// hasClientSecret reports whether the app client has a secret.
func (r *AWSCognitoRepository) hasClientSecret() bool {
	return r.userPoolClientSecret != "" // pragma: allowlist-secret
}
