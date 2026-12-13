// Package vault reads values from a Vault-like key-value API.
package vault

import (
	"context"
	"fmt"
	"maps"

	"github.com/capstan-operator/capstan/httpclient"

	v1 "external-secrets-operator/api/v1"
)

// Client reads values from the key-value API.
type Client struct {
	http *httpclient.Client
}

// New returns a Client for the API at server, authenticated with token.
func New(client *httpclient.Client, server, token string) *Client {
	return &Client{http: client.BaseURL(server).Token(token).AcceptJSON().EnsureSuccessful()}
}

type entry struct {
	Data map[string]string `json:"data"`
}

func (c *Client) get(ctx context.Context, key, version string) (map[string]string, error) {
	client := c.http
	if version != "" {
		client = client.QueryParam("version", version)
	}

	res, err := client.Get(ctx, "/v1/"+key)
	if err != nil {
		return nil, err
	}
	out, err := res.JSON[entry]()
	if err != nil {
		return nil, err
	}

	return out.Data, nil
}

// Read returns the values named by dataFrom, then those named by data, keyed by Secret key.
func (c *Client) Read(ctx context.Context, data []v1.Data, dataFrom []v1.RemoteRef) (map[string]string, error) {
	values := map[string]string{}

	for _, ref := range dataFrom {
		entry, err := c.get(ctx, ref.Key, ref.Version)
		if err != nil {
			return nil, err
		}
		maps.Copy(values, entry)
	}

	for _, d := range data {
		entry, err := c.get(ctx, d.RemoteRef.Key, d.RemoteRef.Version)
		if err != nil {
			return nil, err
		}
		value, ok := entry[d.RemoteRef.Property]
		if !ok {
			return nil, fmt.Errorf("%q has no property %q", d.RemoteRef.Key, d.RemoteRef.Property)
		}
		values[d.SecretKey] = value
	}

	return values, nil
}
