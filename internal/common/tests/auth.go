package tests

import (
	"context"
	"net/http"
	"testing"

	"github.com/fn121/hayugawe/internal/common/client/auth"
	"github.com/stretchr/testify/require"
)

type AuthHTTPClient struct {
	client *auth.ClientWithResponses
}

func NewAuthHTTPClient(t *testing.T) AuthHTTPClient {
	// @todo @fix Add token if needed with add optional args
	// see https://github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/blob/8ecfcdf05b1462c4757bd2dcac9086c78e9f7791/internal/common/tests/clients.go#L39
	client, err := auth.NewClientWithResponses(serverConfigList.auth.ServerUrl)
	require.NoError(t, err)

	return AuthHTTPClient{
		client: client,
	}
}

func (c AuthHTTPClient) Register(t *testing.T, body auth.RegisterJSONRequestBody) {
	ctx := context.Background()
	resp, err := c.client.RegisterWithResponse(ctx, body)
	require.NoError(t, err)

	require.Equal(t, http.StatusCreated, resp.StatusCode())
}

func (c AuthHTTPClient) Login(t *testing.T, body auth.LoginJSONRequestBody) (accessToken string)  {
	ctx := context.Background()
	resp, err := c.client.LoginWithResponse(ctx, body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())
	require.NotNil(t, resp.JSON200)

	return resp.JSON200.AccessToken
}

func (c AuthHTTPClient) GetProfile(t *testing.T, accessToken string) auth.UserProfileResponse  {
	ctx := context.Background()

	resp, err := c.client.GetProfileWithResponse(ctx, func(ctx context.Context, req *http.Request) error {
		if accessToken != "" {
			req.Header.Set("Authorization", "Bearer " + accessToken)
		}
		return nil
	})

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())
	require.NotNil(t, resp.JSON200)

	return *resp.JSON200
}