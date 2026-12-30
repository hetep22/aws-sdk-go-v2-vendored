# aws-sdk-go-v2-vendored

A Go module that pins a curated set of [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2)
modules and vendors them, together with all of their dependencies, into `vendor/` so they
build with no network access.

**Services:** EC2, DynamoDB, S3, SNS, SQS, STS, Lambda, Secrets Manager, CloudWatch Logs
**Helpers:** `config`, `credentials`, `feature/dynamodb/attributevalue`, `feature/s3/transfermanager`
**Pulled in automatically:** SSO / SSO-OIDC / Sign-In (for `aws sso login` profiles), DynamoDB Streams, IMDS, smithy-go

> `feature/s3/transfermanager` (v0.x, pre-1.0) is used instead of the deprecated
> `feature/s3/manager` — see https://github.com/aws/aws-sdk-go-v2/discussions/3306.

## Usage

```go
c, err := awsvendored.New(ctx, config.WithRegion("us-east-1"))
if err != nil { ... }
out, err := c.S3.ListBuckets(ctx, &s3.ListBucketsInput{})
```

`New` uses the standard credential chain (env vars, `~/.aws/config` and
`~/.aws/credentials`, SSO, IMDS, ...). Use `NewFromConfig` if you already have an `aws.Config`.
You can also ignore the wrapper and import the vendored SDK packages directly.

## Build / test offline

```sh
GOFLAGS=-mod=vendor GOPROXY=off go test ./...
```

The tests need no AWS account: they send real signed SDK requests to a local fake endpoint.

## Adding a service

```sh
go get github.com/aws/aws-sdk-go-v2/service/<name>@latest
# import it somewhere in the module (e.g. add a client to awsvendored.go), then:
go mod tidy
go mod vendor
```

## Updating

```sh
go get -u ./...
go mod tidy
go mod vendor
```

## Vendored modules

| Module | Version | License file |
|---|---|---|
| github.com/aws/aws-sdk-go-v2 | v1.51.4 | `vendor/github.com/aws/aws-sdk-go-v2/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream | v1.8.4 | `vendor/github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/config | v1.34.5 | `vendor/github.com/aws/aws-sdk-go-v2/config/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/credentials | v1.22.5 | `vendor/github.com/aws/aws-sdk-go-v2/credentials/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue | v1.21.35 | `vendor/github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/feature/ec2/imds | v1.20.19 | `vendor/github.com/aws/aws-sdk-go-v2/feature/ec2/imds/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager | v0.6.12 | `vendor/github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/internal/configsources | v1.5.22 | `vendor/github.com/aws/aws-sdk-go-v2/internal/configsources/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 | v2.8.22 | `vendor/github.com/aws/aws-sdk-go-v2/internal/endpoints/v2/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/internal/v4a | v1.5.22 | `vendor/github.com/aws/aws-sdk-go-v2/internal/v4a/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs | v1.96.3 | `vendor/github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/dynamodb | v1.76.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/dynamodb/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/dynamodbstreams | v1.50.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/ec2 | v1.358.2 | `vendor/github.com/aws/aws-sdk-go-v2/service/ec2/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding | v1.13.34 | `vendor/github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/checksum | v1.11.23 | `vendor/github.com/aws/aws-sdk-go-v2/service/internal/checksum/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery | v1.13.22 | `vendor/github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/presigned-url | v1.14.22 | `vendor/github.com/aws/aws-sdk-go-v2/service/internal/presigned-url/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/s3shared | v1.21.4 | `vendor/github.com/aws/aws-sdk-go-v2/service/internal/s3shared/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/lambda | v1.122.4 | `vendor/github.com/aws/aws-sdk-go-v2/service/lambda/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/s3 | v1.119.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/s3/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/secretsmanager | v1.53.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/secretsmanager/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/signin | v1.16.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/signin/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sns | v1.50.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/sns/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sqs | v1.55.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/sqs/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sso | v1.41.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/sso/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/ssooidc | v1.46.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/ssooidc/LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sts | v1.57.5 | `vendor/github.com/aws/aws-sdk-go-v2/service/sts/LICENSE.txt` |
| github.com/aws/smithy-go | v1.33.1 | `vendor/github.com/aws/smithy-go/LICENSE` |
