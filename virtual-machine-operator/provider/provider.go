// Package provider calls the API of the outside machine provider.
package provider

import (
	"context"
	"time"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/httpclient"
)

var calls = operator.Histogram("vmoperator_provider_call_duration_seconds", "Calls to the provider API.", "operation")

// Machine is a machine as the provider describes it.
type Machine struct {
	ID     string `json:"id,omitempty"`
	Image  string `json:"image"`
	CPU    int    `json:"cpu"`
	Memory string `json:"memory"`
	Phase  string `json:"phase,omitempty"`
}

// Client calls the provider API.
type Client struct {
	http *httpclient.Client
}

// New returns a Client for the provider API at endpoint, authenticated with token.
func New(client *httpclient.Client, endpoint, token string) *Client {
	return &Client{http: client.BaseURL(endpoint).Token(token).AcceptJSON().EnsureSuccessful()}
}

func observe(operation string, started time.Time) {
	calls.With(operation).Observe(time.Since(started).Seconds())
}

// FindOrCreate creates the machine, or returns the one that key already created.
func (c *Client) FindOrCreate(ctx context.Context, key string, m Machine) (Machine, error) {
	defer observe("create", time.Now())

	res, err := c.http.Header("Idempotency-Key", key).JSON(m).Post(ctx, "/vms")
	if err != nil {
		return Machine{}, err
	}

	return res.JSON[Machine]()
}

// Delete deletes the machine with the given id.
func (c *Client) Delete(ctx context.Context, id string) error {
	defer observe("delete", time.Now())

	_, err := c.http.Delete(ctx, "/vms/"+id)

	return err
}
