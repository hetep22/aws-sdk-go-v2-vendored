package awsvendored

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// fakeAWS answers a few JSON-protocol operations so requests run through the
// full SDK stack (serialize, SigV4 sign, send, deserialize) with no network.
func fakeAWS(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			t.Errorf("request not SigV4-signed: %q", r.Header.Get("Authorization"))
		}
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		switch target := r.Header.Get("X-Amz-Target"); target {
		case "DynamoDB_20120810.ListTables":
			io.WriteString(w, `{"TableNames":["orders","users"]}`)
		case "AmazonSQS.ListQueues":
			io.WriteString(w, `{"QueueUrls":["https://sqs.us-east-1.amazonaws.com/123456789012/jobs"]}`)
		default:
			t.Errorf("unexpected operation %q", target)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
}

func testClients(t *testing.T, endpoint string) *Clients {
	t.Helper()
	c, err := New(context.Background(),
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("AKIDTEST", "secret", "")),
		config.WithBaseEndpoint(endpoint),
		config.WithSharedConfigProfile(""),
		config.WithEC2IMDSClientEnableState(1 /* imds.ClientDisabled */),
	)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAllClientsConstructed(t *testing.T) {
	c := testClients(t, "http://127.0.0.1:1")
	if c.EC2 == nil || c.DynamoDB == nil || c.S3 == nil || c.S3Transfer == nil ||
		c.SNS == nil || c.SQS == nil || c.STS == nil || c.Lambda == nil || c.SecretsManager == nil || c.CloudWatchLogs == nil {
		t.Fatalf("nil client in %+v", c)
	}
	if c.Config.Region != "us-east-1" {
		t.Fatalf("region = %q", c.Config.Region)
	}
}

func TestRequestsAgainstFakeEndpoint(t *testing.T) {
	srv := fakeAWS(t)
	defer srv.Close()
	c := testClients(t, srv.URL)
	ctx := context.Background()

	tables, err := c.DynamoDB.ListTables(ctx, &dynamodb.ListTablesInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(tables.TableNames) != 2 || tables.TableNames[0] != "orders" {
		t.Fatalf("tables = %v", tables.TableNames)
	}

	queues, err := c.SQS.ListQueues(ctx, &sqs.ListQueuesInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(queues.QueueUrls) != 1 || !strings.HasSuffix(queues.QueueUrls[0], "/jobs") {
		t.Fatalf("queues = %v", queues.QueueUrls)
	}
}

func TestAttributeValueRoundTrip(t *testing.T) {
	type Item struct {
		ID    string   `dynamodbav:"id"`
		Count int      `dynamodbav:"count"`
		Tags  []string `dynamodbav:"tags,stringset"`
	}
	in := Item{ID: "x1", Count: 7, Tags: []string{"a", "b"}}
	av, err := attributevalue.MarshalMap(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Item
	if err := attributevalue.UnmarshalMap(av, &out); err != nil {
		t.Fatal(err)
	}
	if out.ID != in.ID || out.Count != in.Count || len(out.Tags) != 2 {
		t.Fatalf("round trip mismatch: %+v", out)
	}
	_ = aws.String // keep aws import used for readers copying this file
}
