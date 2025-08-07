package utils

import (
	"fmt"
	"github.com/aws/aws-sdk-go/aws"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ssm"
	"github.com/aws/aws-sdk-go/service/ssm/ssmiface"
)

func GetParameterWithDecryption(paramStore string) (string, error) {
	sess := session.Must(session.NewSessionWithOptions(session.Options{
		SharedConfigState: session.SharedConfigEnable,
	}))

	svc := ssm.New(sess)

	results, err := getParameter(svc, &paramStore)
	if err != nil {
		fmt.Println("ERROR:", err)
		return "", nil
	}

	return *results.Parameter.Value, nil
}

func getParameter(svc ssmiface.SSMAPI, name *string) (*ssm.GetParameterOutput, error) {
	results, err := svc.GetParameter(&ssm.GetParameterInput{
		Name:           name,
		WithDecryption: aws.Bool(true),
	})

	return results, err
}
