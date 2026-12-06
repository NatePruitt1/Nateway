package auth

import (
	"ApiGateway/internal/middleware"
	"ApiGateway/internal/route"
	"crypto/rsa"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/valyala/fasthttp"
)

type Authenticator struct {
	Keys map[string]*rsa.PublicKey
}

func extractToken(header string) string {
	if header == "" {
		return header
	} else {
		splauth := strings.Split(header, " ")
		if len(splauth) == 2 && splauth[0] == "Bearer" {
			return splauth[1]
		}
	}

	return ""
}

func (auth *Authenticator) verifyToken(token, keyname string) (bool, error) {
	var claims jwt.RegisteredClaims

	key, ok := auth.Keys[keyname]
	if !ok {
		return false, fmt.Errorf("Keyname not found in Keys")
	}

	// Checks the standard fields for you.
	parsedToken, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", t.Header["alg"])
		}
		return key, nil
	})

	if err != nil {
		return false, err
	}

	if !parsedToken.Valid {
		return false, nil
	}

	return true, nil
}

func Middleware(auth Authenticator) middleware.Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			endpoint := route.FromContext(ctx)
			if endpoint == nil {
				ctx.Error("Error retrieving endpoint routing information.", http.StatusInternalServerError)
				log.Print("Failed to retrieve endpoint.\n")
				return
			} else if endpoint.AuthRequired {
				token := extractToken(string(ctx.Request.Header.Peek("Authorization")))
				if token != "" {
					valid, err := auth.verifyToken(token, endpoint.AuthKey)
					if err != nil {
						log.Printf("Invalid token error: %v\n", err)
					}
					if !valid {
						ctx.Error("Invalid token", http.StatusUnauthorized)
						log.Print("Invalid Token\n")
						return
					} else {
						next(ctx)
					}
				} else {
					ctx.Error("Token not provided.", http.StatusUnauthorized)
					log.Print("Token not provided.\n")
					return
				}
			} else {
				next(ctx)
			}
		}
	}
}

func loadPrivateKey(path string) (*rsa.PublicKey, error) {
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	rsaKey, err := jwt.ParseRSAPublicKeyFromPEM(pemBytes)
	if err != nil {
		return nil, err
	}

	return rsaKey, nil
}
