# Secrets

Accessor: `client.Secrets()`

Workspace secrets hold values that OpenShell does not return from ordinary
resource operations. Every method returns metadata only; no method returns a
value. A secret can back a provider refresh (see
[Refresh](refresh.md)) only when its `RefreshUse` allows the refresh's token
endpoint; without `RefreshUse` it is reveal-only. `RefreshUse` is set at
creation: changing it later (`SetSecretRefreshUse`) and reading a value
(`RevealSecret`) are for mTLS operators only, and this SDK wraps neither.

## Create

```go
secret, err := client.Secrets().Create(ctx, "default", &v1.SecretCreate{
    Name:        "shared-oauth-client",
    Description: "Client secret of the shared OAuth application",
    Value:       os.Getenv("OAUTH_CLIENT_SECRET"),
    RefreshUse: &v1.SecretRefreshUse{
        AllowedEndpoints: []string{"https://idp.example.com/oauth2/token"},
    },
    Labels: map[string]string{"team": "platform"},
})
```

Leave `RefreshUse` nil to create a reveal-only secret.

## Get

```go
secret, err := client.Secrets().Get(ctx, "default", "shared-oauth-client")
```

## List

Use `List` to page through secret metadata in a named workspace. The gateway
requires a bearer token with the `secret:read` scope and at least the workspace
`user` role. Results include metadata such as name, labels, and when the value
was last written (`ValueUpdatedAt`). Secret values are never returned.

```go
pager, err := client.Secrets().List("team-a", v1.ListOptions{
    PageSize:      25,
    LabelSelector: "env=dev,team=platform",
})
if err != nil {
    return err
}
for {
    page, err := pager.NextPage(ctx)
    if err != nil {
        return err
    }
    if page == nil {
        break
    }
    for _, secret := range page.Items {
        fmt.Println(secret.Name)
    }
}
```

The gateway defaults to 100 items per page and caps the size at 1000. An empty
page can still have a continuation token. To resume, pass its
`NextPageToken` as `ListOptions.PageToken` with the same workspace and label
selector. `ListAll` consumes the pager and returns the collected metadata.

For consumer tests, seed metadata with
`fakeClient.AddSecret("team-a", &v1.Secret{Name: "test-secret"})`. The fake
filters on simple `key=value` pairs. The gateway applies the full label syntax
validation and authorization checks.

## Update

`Update` applies only the fields whose pointers or maps are non-nil. Use a
non-nil empty labels map to remove all labels. Set `ExpectedResourceVersion`
to a nonzero version for optimistic concurrency; zero skips the check.

```go
value := os.Getenv("NEW_API_KEY")
description := "rotated API key"
expectedVersion := secret.ResourceVersion

updated, err := client.Secrets().Update(ctx, "default", "provider-api-key", &v1.SecretUpdate{
    Value:                   &value,
    Description:             &description,
    Labels:                  map[string]string{"environment": "production"},
    ExpectedResourceVersion: expectedVersion,
    RequestID:               uuid.NewString(),
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("updated secret metadata to version %d\n", updated.ResourceVersion)
```

Do not log secret values or include them in error messages. A non-nil empty
`Value` is rejected by the server.

## Delete

```go
result, err := client.Secrets().Delete(ctx, "default", "shared-oauth-client")
```

The gateway refuses to delete a secret while a provider refresh references it;
inline the references first with `Providers().Refresh().InlineSecrets`, or
point the refresh at other material. Pass `v1.DeleteOptions{AllowMissing: true}`
to treat a missing secret as already deleted, and `RequestID` (a UUID) so a
retried delete returns the original outcome instead of deleting a secret
created under the same name in the meantime.

See also: [Error Handling](../error-handling.md), [Testing](../testing.md)
