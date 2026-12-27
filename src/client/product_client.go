
package client

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "strings"
    "time"
)

type Product struct {
    ID    string  `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
    Stock int     `json:"stock"`
}

type ProductAPIResponse struct {
    Success bool    `json:"success"`
    Message string  `json:"message"`
    Data    Product `json:"data"`
}

type ProductClient struct {
    baseURL string
    client  *http.Client
}

func NewProductClient(baseURL string) *ProductClient {
    return &ProductClient{
        baseURL: strings.TrimRight(baseURL, "/"),
        client: &http.Client{
            Timeout: 10 * time.Second,
        },
    }
}

func (c *ProductClient) GetProduct(
    ctx context.Context,
    id string,
) (*Product, error) {

    endpoint := fmt.Sprintf(
        "%s/products/%s",
        c.baseURL,
        url.PathEscape(id),
    )

    req, err := http.NewRequestWithContext(
        ctx,
        http.MethodGet,
        endpoint,
        nil,
    )
    if err != nil {
        return nil, err
    }

    response, err := c.client.Do(req)
    if err != nil {
        return nil, fmt.Errorf("product service request failed: %w", err)
    }
    defer response.Body.Close()

    if response.StatusCode != http.StatusOK {
        return nil, fmt.Errorf(
            "product service returned status %d",
            response.StatusCode,
        )
    }

    var result ProductAPIResponse

    if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("failed to decode product response: %w", err)
    }

    if !result.Success {
        return nil, fmt.Errorf("product service error: %s", result.Message)
    }

    return &result.Data, nil
}
