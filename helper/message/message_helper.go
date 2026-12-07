package message

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	log "github.com/sirupsen/logrus"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const ackDeadline = 2 * time.Minute

type PubsubRoutine struct {
	Client *Client
}

func NewPubsubRoutine() *PubsubRoutine {
	client, err := NewPubsubClient()
	if err != nil {
		log.Fatalf("Client not initialized: %v", err)
	}
	return &PubsubRoutine{
		Client: client,
	}
}

func (d *PubsubRoutine) Subscribe(topic string, method func(interface{}) error) {
	topic = fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), topic)
	log.Info("Listening to the queue ", topic)
	err := d.Client.ReceiveMessage(topic, method)
	if err != nil {
		log.Error(err)
	}
}

func (d *PubsubRoutine) Publish(topic string, req interface{}) error {
	topic = fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), topic)
	_, err := d.Client.Publish(topic, req)
	if err != nil {
		return err
	}
	log.Infof("Published message in %s", topic)
	return nil
}

type Client struct {
	Client    *pubsub.Client
	projectID string
}

func NewPubsubClient() (*Client, error) {
	return newPubsubClient(context.Background(), os.Getenv("GCLOUD_PROJECT"))
}

func newPubsubClient(ctx context.Context, projectID string, opts ...option.ClientOption) (*Client, error) {
	if projectID == "" {
		return nil, errors.New("GCLOUD_PROJECT must be set when MESSAGE_TYPE is pubsub")
	}
	pubsubClient, err := pubsub.NewClient(ctx, projectID, opts...)
	if err != nil {
		return nil, fmt.Errorf("could not create pubsub client: %w", err)
	}
	return &Client{
		Client:    pubsubClient,
		projectID: projectID,
	}, nil
}

func (c *Client) topicPath(topic string) string {
	return fmt.Sprintf("projects/%s/topics/%s", c.projectID, topic)
}

func (c *Client) subscriptionPath(name string) string {
	return fmt.Sprintf("projects/%s/subscriptions/%s", c.projectID, name)
}

// CreateTopicIfNotExists makes sure the topic exists and returns its full resource name.
func (c *Client) CreateTopicIfNotExists(topic string) (string, error) {
	ctx := context.Background()
	name := c.topicPath(topic)
	_, err := c.Client.TopicAdminClient.GetTopic(ctx, &pubsubpb.GetTopicRequest{Topic: name})
	if err == nil {
		return name, nil
	}
	if status.Code(err) != codes.NotFound {
		return "", fmt.Errorf("failed to look up topic %s: %w", topic, err)
	}
	_, err = c.Client.TopicAdminClient.CreateTopic(ctx, &pubsubpb.Topic{Name: name})
	if err != nil && status.Code(err) != codes.AlreadyExists {
		return "", fmt.Errorf("failed to create topic %s: %w", topic, err)
	}
	return name, nil
}

// CreateSubscription creates the subscription for the topic unless it already exists.
func (c *Client) CreateSubscription(name string, topicPath string) error {
	ctx := context.Background()
	subPath := c.subscriptionPath(name)
	_, err := c.Client.SubscriptionAdminClient.GetSubscription(ctx, &pubsubpb.GetSubscriptionRequest{Subscription: subPath})
	if err == nil {
		return nil
	}
	if status.Code(err) != codes.NotFound {
		return fmt.Errorf("failed to look up subscription %s: %w", name, err)
	}
	_, err = c.Client.SubscriptionAdminClient.CreateSubscription(ctx, &pubsubpb.Subscription{
		Name:               subPath,
		Topic:              topicPath,
		AckDeadlineSeconds: int32(ackDeadline / time.Second),
	})
	if err != nil && status.Code(err) != codes.AlreadyExists {
		return err
	}
	log.Infof("Created subscription: %s", name)
	return nil
}

func (c *Client) ClosePubConnection() {
	err := c.Client.Close()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("PubSub Connection Closed")
}

func (c *Client) Publish(name string, input interface{}) (string, error) {
	topicPath, err := c.CreateTopicIfNotExists(name)
	if err != nil {
		return "", err
	}
	msg, err := json.Marshal(input)
	if err != nil {
		log.Error("Unable to convert model to json;")
		return "", err
	}
	ctx := context.Background()
	publisher := c.Client.Publisher(topicPath)
	defer publisher.Stop()
	result := publisher.Publish(ctx, &pubsub.Message{
		Data: msg,
	})
	return result.Get(ctx)
}

func (c *Client) ReceiveMessage(name string, release func(input interface{}) error) error {
	topicPath, err := c.CreateTopicIfNotExists(name)
	if err != nil {
		log.Error(err)
		return err
	}
	if err := c.CreateSubscription(name, topicPath); err != nil {
		log.Error(err)
		return err
	}
	sub := c.Client.Subscriber(c.subscriptionPath(name))
	cctx, ct := context.WithCancel(context.Background())
	defer ct()
	return sub.Receive(cctx, func(ctx context.Context, msg *pubsub.Message) {
		data := msg.Data
		logReceived(name, data)
		msg.Ack()
		if err := release(data); err != nil {
			log.Error(err)
		}
	})
}
