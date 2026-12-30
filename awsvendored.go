// Package awsvendored pins a curated set of AWS SDK for Go v2 modules and
// vendors them, along with all of their dependencies, into ./vendor so they
// can be built offline.
//
// Included: config, credentials, EC2, DynamoDB (+ attributevalue), S3
// (+ transfer manager), SNS, SQS, STS, Lambda, Secrets Manager and
// CloudWatch Logs.
package awsvendored

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	// Imported so it is vendored; use it directly for DynamoDB item (un)marshalling.
	_ "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

// Clients holds one client per included service, all sharing a single aws.Config.
type Clients struct {
	Config         aws.Config
	EC2            *ec2.Client
	DynamoDB       *dynamodb.Client
	S3             *s3.Client
	S3Transfer     *transfermanager.Client // multipart/concurrent uploads, downloads, directories
	SNS            *sns.Client
	SQS            *sqs.Client
	STS            *sts.Client
	Lambda         *lambda.Client
	SecretsManager *secretsmanager.Client
	CloudWatchLogs *cloudwatchlogs.Client
}

// New loads the default AWS config (env vars, shared config/credentials files,
// SSO, IMDS, ...) with any extra options and builds every client from it.
func New(ctx context.Context, optFns ...func(*config.LoadOptions) error) (*Clients, error) {
	cfg, err := config.LoadDefaultConfig(ctx, optFns...)
	if err != nil {
		return nil, err
	}
	return NewFromConfig(cfg), nil
}

// NewFromConfig builds every client from an existing aws.Config.
func NewFromConfig(cfg aws.Config) *Clients {
	s3c := s3.NewFromConfig(cfg)
	return &Clients{
		Config:         cfg,
		EC2:            ec2.NewFromConfig(cfg),
		DynamoDB:       dynamodb.NewFromConfig(cfg),
		S3:             s3c,
		S3Transfer:     transfermanager.New(s3c),
		SNS:            sns.NewFromConfig(cfg),
		SQS:            sqs.NewFromConfig(cfg),
		STS:            sts.NewFromConfig(cfg),
		Lambda:         lambda.NewFromConfig(cfg),
		SecretsManager: secretsmanager.NewFromConfig(cfg),
		CloudWatchLogs: cloudwatchlogs.NewFromConfig(cfg),
	}
}
