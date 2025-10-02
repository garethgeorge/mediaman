package thetvdb

import (
	"fmt"
	"os"
	"sync"
)

var (
	clientErr  error
	client     *Client
	clientOnce sync.Once
)

const (
	ENV_THE_TVDB_API_KEY = "THE_TVDB_API_KEY"
	ENV_THE_TVDB_PIN     = "THE_TVDB_PIN"
)

func SharedClient() (*Client, error) {
	clientOnce.Do(func() {
		if os.Getenv(ENV_THE_TVDB_API_KEY) == "" && os.Getenv(ENV_THE_TVDB_PIN) == "" {
			clientErr = fmt.Errorf("missing environment variables: %s, %s", ENV_THE_TVDB_API_KEY, ENV_THE_TVDB_PIN)
			return
		}

		client = NewClient(os.Getenv(ENV_THE_TVDB_API_KEY), os.Getenv(ENV_THE_TVDB_PIN))
		clientErr = client.Login()
	})
	return client, clientErr
}
