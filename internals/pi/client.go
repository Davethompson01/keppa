
package pi

import (
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "time"
)

type Client struct {
    APIKey  string
    BaseURL string
    HTTP    *http.Client
}

func NewClient() (*Client, error) {
    key := os.Getenv("PI_API_KEY")

    if key == "" {
        return nil, fmt.Errorf("PI_API_KEY is missing")
    }

    return &Client{
        APIKey:  key,
        BaseURL: "https://api.minepi.com",
        HTTP: &http.Client{
            Timeout: 15 * time.Second,
        },
    }, nil
}

type User struct {
    UID      string `json:"uid"`
    Username string `json:"username"`
}

func (c *Client) GetUser(accessToken string) (*User, error) {
    req, err := http.NewRequest(
        http.MethodGet,
        c.BaseURL+"/v2/me",
        nil,
    )
    if err != nil {
        return nil, err
    }

    req.Header.Set(
        "Authorization",
        "Bearer "+accessToken,
    )

    resp, err := c.HTTP.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf(
            "Pi authentication failed: status %d",
            resp.StatusCode,
        )
    }

    var user User

    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, err
    }

    return &user, nil
}
