package middleware

import (
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	userIDKey    = "userID"
	userLoginKey = "userLogin"
)

// TODO: use grpc to auth API instead of using login in access token
type ClaimsWithUserLogin struct {
	UserLogin string `json:"subl"`
	jwt.RegisteredClaims
}

// Authorization is a middleware that handles authorization.
func Authorization(publicKeyBase64 string) (func(c *gin.Context), error) {
	publicKey, err := parsePublicKey(publicKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("parsePublicKey(): %w", err)
	}

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{
				Err: "missing authorization header",
			})

			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{
				Err: "invalid authorization header format",
			})

			return
		}

		token, err := jwt.ParseWithClaims(
			parts[1],
			&ClaimsWithUserLogin{},
			func(token *jwt.Token) (interface{}, error) {
				return publicKey, nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
			jwt.WithExpirationRequired(),
		)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{
				Err: fmt.Sprintf("invalid token: %s", err.Error()),
			})

			return
		}

		if !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{
				Err: "invalid token",
			})

			return
		}

		claims, ok := token.Claims.(*ClaimsWithUserLogin)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{
				Err: "invalid token claims",
			})

			return
		}

		c.Set(userIDKey, claims.RegisteredClaims.Subject)
		c.Set(userLoginKey, claims.UserLogin)
	}, nil
}

// parsePublicKey parses a public key from a base64 encoded string.
func parsePublicKey(publicKeyBase64 string) (*rsa.PublicKey, error) {
	rawPublicKey, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("base64.StdEncoding.DecodeString(): %w", err)
	}

	res, err := jwt.ParseRSAPublicKeyFromPEM(rawPublicKey)
	if err != nil {
		return nil, fmt.Errorf("jwt.ParseRSAPublicKeyFromPEM(): %w", err)
	}

	return res, nil
}

// RetrieveUserID retrieves the user ID from the context.
func RetrieveUserID(c *gin.Context) (uuid.UUID, error) {
	userIDValue, exists := c.Get(userIDKey)
	if !exists {
		return uuid.Nil, fmt.Errorf("%s not found in context", userIDKey)
	}

	userID, ok := userIDValue.(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("parse %s: value is not a string", userIDKey)
	}

	parsedUUID, err := uuid.Parse(userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse %s: %w", userIDKey, err)
	}

	return parsedUUID, nil
}

// RetrieveUserLogin retrieves the user login from the context.
func RetrieveUserLogin(c *gin.Context) (string, error) {
	userLoginValue, exists := c.Get(userLoginKey)
	if !exists {
		return "", fmt.Errorf("%s not found in context", userLoginKey)
	}

	return userLoginValue.(string), nil
}
