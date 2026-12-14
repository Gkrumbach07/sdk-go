// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fake

import (
	"context"
	"fmt"
	"strings"
	"testing"

	v1 "github.com/ai-openshell/sdk-go/openshell/v1"
	"github.com/ai-openshell/sdk-go/openshell/v1/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecretCreateGetDelete(t *testing.T) {
	client, _ := newTestSecretClient()
	ctx := context.Background()

	created, err := client.Create(ctx, "team-a", &types.SecretCreate{
		Name:        "oauth-client",
		Description: "shared",
		Value:       "s3cret",
		RefreshUse:  &types.SecretRefreshUse{AllowedEndpoints: []string{"https://idp.example/token"}},
		Labels:      map[string]string{"team": "platform"},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, "oauth-client", created.Name)
	assert.Equal(t, "team-a", created.Workspace)
	assert.Equal(t, "shared", created.Description)
	assert.Equal(t, map[string]string{"team": "platform"}, created.Labels)
	require.NotNil(t, created.RefreshUse)
	assert.Equal(t, []string{"https://idp.example/token"}, created.RefreshUse.AllowedEndpoints)
	assert.Equal(t, uint64(1), created.ResourceVersion)
	assert.False(t, created.CreatedAt.IsZero())
	assert.False(t, created.ValueUpdatedAt.IsZero())

	got, err := client.Get(ctx, "team-a", "oauth-client")
	require.NoError(t, err)
	assert.Equal(t, created, got)

	_, err = client.Get(ctx, "other", "oauth-client")
	assert.True(t, types.IsNotFound(err), "secrets are scoped to their workspace")

	_, err = client.Create(ctx, "team-a", &types.SecretCreate{Name: "oauth-client", Value: "x"})
	assert.True(t, types.IsAlreadyExists(err))

	result, err := client.Delete(ctx, "team-a", "oauth-client")
	require.NoError(t, err)
	assert.Equal(t, types.DeletionCompleted, result.Outcome)

	_, err = client.Delete(ctx, "team-a", "oauth-client")
	assert.True(t, types.IsNotFound(err))
	result, err = client.Delete(ctx, "team-a", "oauth-client", v1.DeleteOptions{AllowMissing: true})
	require.NoError(t, err)
	assert.Equal(t, types.DeletionAlreadyAbsent, result.Outcome)
}

func TestSecretCreateValidates(t *testing.T) {
	client, _ := newTestSecretClient()
	ctx := context.Background()

	for name, create := range map[string]*types.SecretCreate{
		"nil":             nil,
		"no name":         {Value: "v"},
		"empty value":     {Name: "s"},
		"empty endpoints": {Name: "s", Value: "v", RefreshUse: &types.SecretRefreshUse{}},
		"not a url":       refreshUse("not-a-url"),
		"no host":         refreshUse("https:///token"),
		"plain http":      refreshUse("http://idp.example/token"),
		"other scheme":    refreshUse("ftp://idp.example/token"),
		"user info":       refreshUse("https://user:pw@idp.example/token"),
		"query":           refreshUse("https://idp.example/token?x=1"),
		"fragment":        refreshUse("https://idp.example/token#frag"),
		"too many":        refreshUse(seventeenEndpoints()...),
		"too long":        refreshUse("https://idp.example/" + strings.Repeat("a", 2048)),
	} {
		_, err := client.Create(ctx, "default", create)
		assert.True(t, types.IsInvalidArgument(err), name)
	}
}

func refreshUse(endpoints ...string) *types.SecretCreate {
	return &types.SecretCreate{Name: "s", Value: "v", RefreshUse: &types.SecretRefreshUse{AllowedEndpoints: endpoints}}
}

func seventeenEndpoints() []string {
	endpoints := make([]string, 17)
	for i := range endpoints {
		endpoints[i] = fmt.Sprintf("https://idp%d.example/token", i)
	}
	return endpoints
}

func TestSecretCreateNormalizesEndpoints(t *testing.T) {
	client, _ := newTestSecretClient()

	created, err := client.Create(context.Background(), "default", refreshUse(
		" HTTPS://Login.Example.COM:443 ",
		"https://login.example.com/",
		"https://login.example.com:8443/oauth/token",
		"http://localhost:8080/token",
		"http://127.0.0.1/token",
		"http://[::1]:80/token",
	))

	require.NoError(t, err)
	assert.Equal(t, []string{
		"http://127.0.0.1/token",
		"http://[::1]/token",
		"http://localhost:8080/token",
		"https://login.example.com/",
		"https://login.example.com:8443/oauth/token",
	}, created.RefreshUse.AllowedEndpoints)
}

func TestSecretCreateDeepCopies(t *testing.T) {
	client, _ := newTestSecretClient()
	create := &types.SecretCreate{
		Name:       "s",
		Value:      "v",
		RefreshUse: &types.SecretRefreshUse{AllowedEndpoints: []string{"https://idp.example/token"}},
		Labels:     map[string]string{"k": "v"},
	}
	_, err := client.Create(context.Background(), "default", create)
	require.NoError(t, err)

	create.Labels["k"] = "mutated"
	create.RefreshUse.AllowedEndpoints[0] = "mutated"
	got, err := client.Get(context.Background(), "default", "s")
	require.NoError(t, err)
	assert.Equal(t, "v", got.Labels["k"])
	assert.Equal(t, "https://idp.example/token", got.RefreshUse.AllowedEndpoints[0])
}

func TestSecretClosedClient(t *testing.T) {
	client := newFakeSecretClient(newobjectStore(secretName, copySecret), func() bool { return true })
	ctx := context.Background()

	_, err := client.Create(ctx, "default", &types.SecretCreate{Name: "s", Value: "v"})
	assert.True(t, types.IsUnavailable(err))
	_, err = client.Get(ctx, "default", "s")
	assert.True(t, types.IsUnavailable(err))
	_, err = client.Delete(ctx, "default", "s")
	assert.True(t, types.IsUnavailable(err))
}
