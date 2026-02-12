package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient() *Client {
	return &Client{
		&http.Client{},
		"https://api.coingecko.com/api/v3",
	}
}

func (c *Client) GetPrice(ids []string) (map[string]float64, error) {
	idsParam := strings.Join(ids, ",")
	URL := fmt.Sprintf("%s/simple/price?ids=%s&vs_currencies=usd", c.baseURL, idsParam)
	response, err := c.httpClient.Get(URL)
	if err != nil {
		return nil, fmt.Errorf("requesting coingecko: %s", err)
	}
	defer response.Body.Close()
	var data map[string]map[string]float64
	err = json.NewDecoder(response.Body).Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("decoding json error: %s", err)
	}
	result := make(map[string]float64)
	for id, currency := range data {
		if price, ok := currency["usd"]; ok {
			result[id] = price
		}
	}
	return result, nil
}
