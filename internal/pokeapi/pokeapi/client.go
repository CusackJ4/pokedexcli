package pokeapi

import (
	"net/http"
	"time"

	"github.com/cusackj4/pokedexcli/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	pokecache  *pokecache.Cache
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		pokecache: pokecache.NewCache(60 * time.Second),
	}
}
