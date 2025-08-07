package apigw_authorizer

import (
	"fmt"
	"github.com/golang-jwt/jwt/v4"
	"github.com/lestrrat-go/jwx/v2/jwk"
	log "github.com/sirupsen/logrus"
)

func DecodeVerify(tokenString, appClientID string, keys jwk.Set) (jwt.MapClaims, bool) {
	accessClaims := jwt.MapClaims{}
	tokenObj, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			log.Errorf("unexpected signing method: %v", token.Header["alg"])
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		kid := token.Header["kid"].(string)
		jwKey, found := keys.LookupKeyID(kid)
		if !found {
			return nil, fmt.Errorf("key with specified kid is not present in jwks")
		}
		var pKey interface{}
		err := jwKey.Raw(&pKey)
		if err != nil {
			return nil, fmt.Errorf("could not parse pubkey")
		}
		return pKey, nil
	})

	if err != nil {
		log.Errorf(" parsed token:  %v", err)
		return accessClaims, false
	}

	if !tokenObj.Valid {
		log.Errorf("invalid token!")
		return accessClaims, false
	}

	claims, ok := tokenObj.Claims.(jwt.MapClaims)
	return claims, ok
}
