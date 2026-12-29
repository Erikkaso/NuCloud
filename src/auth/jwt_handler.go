package auth

import (
 "github.com/golang-jwt/jwt/v5"
 "time"
 "fmt"
)

type TokenService struct{ secretKey []byte }

func NewTokenService(secretKey []byte) *TokenService {
    return &TokenService{secretKey: secretKey}
}

func (t *TokenService) CreateToken(user_id string) (string, error) {
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, 
        jwt.MapClaims{ 
        "sub": user_id, 
        "exp": time.Now().Add(time.Hour * 24).Unix(), 
        })

    tokenString, err := token.SignedString(t.secretKey); if err != nil { return "", err }

 return tokenString, nil
}

func (t *TokenService) verifyToken(tokenString string) error {
   token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
      return t.secretKey, nil
   })
  
   if err != nil {
      return err
   }
  
   if !token.Valid {
      return fmt.Errorf("invalid token")
   }
  
   return nil
}