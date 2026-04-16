package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"go-rest/internal/config"
)

type Client struct {
	client          *mongo.Client
	database        *mongo.Database
	auditCollection string
	auditTTL        time.Duration
	pingTimeout     time.Duration
}

func New(cfg config.MongoConfig) (*Client, error) {
	connectTimeout := time.Duration(cfg.ConnectTimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.URI))
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}

	mongoClient := &Client{
		client:          client,
		database:        client.Database(cfg.Database),
		auditCollection: cfg.AuditCollection,
		auditTTL:        time.Duration(cfg.AuditTTLHours) * time.Hour,
		pingTimeout:     time.Duration(cfg.PingTimeoutSeconds) * time.Second,
	}

	if err := mongoClient.Ping(context.Background()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}

	if err := mongoClient.ensureIndexes(context.Background()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}

	return mongoClient, nil
}

func (c *Client) AuditCollection() *mongo.Collection {
	return c.database.Collection(c.auditCollection)
}

func (c *Client) AuditTTL() time.Duration {
	return c.auditTTL
}

func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.pingTimeout)
	defer cancel()

	if err := c.client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("ping mongo: %w", err)
	}

	return nil
}

func (c *Client) Close(ctx context.Context) error {
	return c.client.Disconnect(ctx)
}

func (c *Client) ensureIndexes(ctx context.Context) error {
	_, err := c.AuditCollection().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().
				SetName("audit_expires_at_ttl").
				SetExpireAfterSeconds(0),
		},
		{
			Keys: bson.D{{Key: "request_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().
				SetName("audit_request_id_created_at"),
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().
				SetName("audit_status_created_at"),
		},
	})
	if err != nil {
		return fmt.Errorf("create mongo indexes: %w", err)
	}

	return nil
}
