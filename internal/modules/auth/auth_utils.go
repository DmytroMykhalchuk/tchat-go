package auth

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/api/idtoken"
)

type GoogleUser struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func VerifyGoogleIDToken(idToken string) (*GoogleUser, error) {
	payload, err := idtoken.Validate(context.Background(), idToken, os.Getenv("GOOGLE_CLIENT_ID"))
	if err != nil {
		return nil, fmt.Errorf("invalid id_token: %w", err)
	}

	user := &GoogleUser{
		Email:   payload.Claims["email"].(string),
		Name:    payload.Claims["name"].(string),
		Picture: payload.Claims["picture"].(string),
	}

	// for k, v := range payload.Claims {
	//     log.Info().Msgf("%s: %v\n", k, v)
	// }

	return user, nil
}
