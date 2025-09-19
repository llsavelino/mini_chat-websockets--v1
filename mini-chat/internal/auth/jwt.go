package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	SecretKey     = "169e5ed6-94b7-11f0-bf29-325096b39f47"
	TokenDuration = 24 * time.Hour
)

type Claims struct {
	User string `json:"user"`
	jwt.RegisteredClaims
}

// GenerateToken cria um JWT para o usuário.
func GenerateToken(user string) (string, error) {
	claims := &Claims{
		User: user,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(TokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(SecretKey))
	if err != nil {
		return "", err
	}

	fmt.Println("Token gerado para user", user, ":", signedToken)

	return signedToken, nil
}

func ValidateToken(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de assinatura inesperado: %v", token.Header["alg"])
		}
		return []byte(SecretKey), nil
	})
	if err != nil {
		fmt.Println("Erro ao parsear token:", err)
		return "", err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		fmt.Println("Falha ao converter claims")
		return "", fmt.Errorf("não foi possível converter claims")
	}
	if !token.Valid {
		fmt.Println("Token inválido ou expirado")
		return "", fmt.Errorf("token inválido ou expirado")
	}

	fmt.Println("Token válido para usuário:", claims.User)
	return claims.User, nil
}
