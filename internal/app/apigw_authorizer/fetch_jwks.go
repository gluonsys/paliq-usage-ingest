package apigw_authorizer

import (
	"context"
	"fmt"
	"github.com/lestrrat-go/jwx/v2/jwk"
)

const cognitoKeyRetrieveURLTemplate = "https://cognito-idp.%s.amazonaws.com/%s/.well-known/jwks.json"

func GetKeySet(ctx context.Context, region, userPoolID string) (jwk.Set, error) {
	url := fmt.Sprintf(cognitoKeyRetrieveURLTemplate, region, userPoolID)
	return jwk.Fetch(ctx, url)
}
