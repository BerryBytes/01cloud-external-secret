package message

import (
	"context"
	"sync"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"cloud.google.com/go/pubsub/v2/pstest"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const testProject = "test-project"

func newTestClient(t *testing.T) *Client {
	t.Helper()
	srv := pstest.NewServer()
	t.Cleanup(func() { _ = srv.Close() })

	c, err := newPubsubClient(context.Background(), testProject,
		option.WithEndpoint(srv.Addr),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	)
	if err != nil {
		t.Fatalf("newPubsubClient: %v", err)
	}
	t.Cleanup(c.ClosePubConnection)
	return c
}

func TestNewPubsubClientRequiresProject(t *testing.T) {
	_, err := newPubsubClient(context.Background(), "")
	if err == nil {
		t.Fatal("expected an error when GCLOUD_PROJECT is empty")
	}
}

func TestCreateTopicIfNotExistsIsIdempotent(t *testing.T) {
	c := newTestClient(t)
	want := "projects/" + testProject + "/topics/ns-external-secret"

	for i := 0; i < 2; i++ {
		got, err := c.CreateTopicIfNotExists("ns-external-secret")
		if err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
		if got != want {
			t.Fatalf("call %d: topic path = %q, want %q", i+1, got, want)
		}
	}
}

func TestCreateSubscriptionIsIdempotentAndSetsAckDeadline(t *testing.T) {
	c := newTestClient(t)
	topic, err := c.CreateTopicIfNotExists("ns-external-secret")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := c.CreateSubscription("ns-external-secret", topic); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}

	sub, err := c.Client.SubscriptionAdminClient.GetSubscription(context.Background(),
		&pubsubpb.GetSubscriptionRequest{Subscription: c.subscriptionPath("ns-external-secret")})
	if err != nil {
		t.Fatal(err)
	}
	if sub.GetTopic() != topic {
		t.Fatalf("subscription topic = %q, want %q", sub.GetTopic(), topic)
	}
	if got := sub.GetAckDeadlineSeconds(); got != 120 {
		t.Fatalf("ack deadline = %ds, want 120s", got)
	}
}

func TestPublishAndReceive(t *testing.T) {
	c := newTestClient(t)
	const name = "ns-external-secret"

	// Create the subscription first so the published message is retained for it.
	topic, err := c.CreateTopicIfNotExists(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.CreateSubscription(name, topic); err != nil {
		t.Fatal(err)
	}

	if _, err := c.Publish(name, map[string]string{"namespace": "demo"}); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	received := make(chan string, 1)
	var once sync.Once
	done := make(chan error, 1)
	go func() {
		done <- c.ReceiveMessage(name, func(input interface{}) error {
			once.Do(func() { received <- string(input.([]byte)) })
			return nil
		})
	}()

	select {
	case got := <-received:
		if got != `{"namespace":"demo"}` {
			t.Fatalf("payload = %s", got)
		}
	case err := <-done:
		t.Fatalf("ReceiveMessage returned early: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for message")
	}
}
