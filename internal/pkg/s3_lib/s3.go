package s3_lib

import (
	"bytes"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"time"
)

type S3Interface interface {
	GeneratePreSignedPutURL(bucket string, key string) (string, http.Header, error)
	ReadFileStream(bucket string, key string) (string, error)
}

type S3Client struct {
	client *s3.S3
}

func NewS3Client(region string) (*S3Client, error) {
	log.Infof("NewS3Client for region %s", region)
	sess, err := session.NewSession(&aws.Config{Region: aws.String(region)})
	if err != nil {
		return nil, err
	}
	s3Client := s3.New(sess)

	return &S3Client{client: s3Client}, nil
}

func (s *S3Client) GeneratePreSignedPutURL(bucket string, key string) (string, http.Header, error) {
	req, _ := s.client.PutObjectRequest(&s3.PutObjectInput{
		Bucket:               aws.String(bucket),
		Key:                  aws.String(key),
		ServerSideEncryption: aws.String("aws:kms"),
	})
	str, header, err := req.PresignRequest(utils.S3PreSignedURLExpiresInMinutes * time.Minute)
	if err != nil {
		return "", nil, err
	}
	return str, header, nil
}

func (s *S3Client) GeneratePreSignedGetURL(bucket string, key string, expires time.Duration) (string, error) {
	req, _ := s.client.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	str, err := req.Presign(expires)
	if err != nil {
		return "", err
	}
	return str, nil
}

func (s *S3Client) ReadBytes(bucket string, key string, startByte, endByte int) ([]byte, error) {
	byteRange := "bytes=" + strconv.Itoa(startByte-1) + "-" + strconv.Itoa(endByte-1)
	input := &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Range:  aws.String(byteRange),
	}
	out, err := s.client.GetObject(input)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrS3GetObjectFailure, err)
	}
	defer out.Body.Close()
	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(out.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrS3GetObjectFailure, err)
	}
	return buf.Bytes(), nil
}

func (s *S3Client) GetFile(bucket string, key string) ([]byte, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}
	out, err := s.client.GetObject(input)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrS3GetObjectFailure, err)
	}
	defer out.Body.Close()
	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(out.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrS3GetObjectFailure, err)
	}
	return buf.Bytes(), nil
}

func (s *S3Client) SaveFile(bucket string, key string, fileBytes []byte) error {
	input := &s3.PutObjectInput{
		Bucket:               aws.String(bucket),
		Key:                  aws.String(key),
		Body:                 bytes.NewReader(fileBytes),
		ContentLength:        aws.Int64(int64(len(fileBytes))),
		ContentType:          aws.String(http.DetectContentType(fileBytes)),
		ContentDisposition:   aws.String("attachment"),
		ServerSideEncryption: aws.String("aws:kms"),
	}
	_, err := s.client.PutObject(input)
	if err != nil {
		return err
	}
	return nil
}
