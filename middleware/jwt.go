package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Generate JWT
func GenerateJWT(userID string) (string, error) { //Here, userID is set to be the claims to generate the token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":    time.Now().Add(time.Hour * 24).Unix(),
	})

	// secret key - It is stored in the env file which is called using os.Getenv with the key which returns a string value
	secret := os.Getenv("JWT_SECRET")

	tokenString, err := token.SignedString([]byte(secret))	//we have to change the secret into a byte format(it must be in a byte format) from string format
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// Verify JWT
func VerifyJWT(tokenString string) (*jwt.Token, error) {
	secret := os.Getenv("JWT_SECRET")	//secret key

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok { //if ok is not ok i.e if ok(the signing method) is false
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"]) //Check this out - fmt.Errorf("Unexpected Signing Method: %v", t.Method.Alg()) is better practice
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	return token, nil
}

// Middleware
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization") //Get the token
		if authHeader == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ") //Remove the "Bearer" and space i.e ("Bearer ") from thne token

		_, err := VerifyJWT(tokenString) //Verify the token
		if err != nil {
			http.Error(w, "invalid token", http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Get User ID From Token (To get the user ID from the token of any user)
func GetUserIDFromToken(r *http.Request) (uint, error) {
	authHeader := r.Header.Get("Authorization") //Get the token
	if authHeader == "" {
		return 0, fmt.Errorf("authorization header required")
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ") //Remove the "Bearer" and space i.e ("Bearer ") from thne token

	token, err := VerifyJWT(tokenString) //Verify the token
	if err != nil {
		return 0, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, fmt.Errorf("could not parse claims")
	}

	userID, ok := claims["user_id"].(string)  //the value for the user_id is in string but because Go does not know the type of value in user_id because claims can hold any value, we have to specify that its a string (.string) first and later convert it into integer and finally into uint (i.e the value UserID must be in --- gorm.model)
	if !ok{
		return 0, fmt.Errorf("user ID not found in token")
	}

	userIDInt, _ := strconv.Atoi(userID)	//Conversion to integer ..... we blocked out the error

	return uint(userIDInt), nil	//Conversion to uint
}


