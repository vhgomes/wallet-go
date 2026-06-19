package sqs

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sqs"
	"github.com/vhgomes/wallet-go/pkg/logging"
)

type SQSClient struct {
	*sqs.SQS
}

func NewClient(queueURL string, region string, maxRetries int) (*SQSClient, error) {
	logging.Info("Inicializing SQS NewClient")

	sess, err := session.NewSession(&aws.Config{
		Region:     aws.String(region),
		Endpoint:   aws.String(queueURL),
		MaxRetries: aws.Int(maxRetries),
	})

	if err != nil {
		logging.Error("Failed to create SQS session", err)
		return nil, err
	}

	client := sqs.New(sess)
	logging.Info("SQS client created successfully")
	return &SQSClient{client}, nil
}
