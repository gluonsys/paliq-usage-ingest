package ses_lib

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ses"
	log "github.com/sirupsen/logrus"
)

type SesClient struct {
	client *ses.SES
}

func NewSesClient(region string) (*SesClient, error) {
	log.Infof("NewSesClient for region %s", region)
	sess, err := session.NewSession(&aws.Config{Region: aws.String(region)})
	if err != nil {
		return nil, err
	}
	sesClient := ses.New(sess)

	return &SesClient{client: sesClient}, nil
}
