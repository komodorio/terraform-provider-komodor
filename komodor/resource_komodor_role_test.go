package komodor

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceKomodorRoleUpdateSendsPUT(t *testing.T) {
	var putPath string
	var putBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			putPath = r.URL.Path
			putBody, _ = io.ReadAll(r.Body)
		}
		_, _ = w.Write([]byte(`{"id":"x","name":"renamed","isDefault":false}`))
	}))
	defer srv.Close()

	d := schema.TestResourceDataRaw(t, resourceKomodorRole().Schema, map[string]interface{}{
		"name":       "renamed",
		"is_default": false,
	})
	d.SetId("x")

	diags := resourceKomodorRoleUpdate(context.Background(), d, NewClient("key", srv.URL))
	require.False(t, diags.HasError(), "%v", diags)
	assert.Equal(t, "/api/v2/rbac/roles/x", putPath)
	assert.JSONEq(t, `{"name":"renamed"}`, string(putBody))
}

func TestResourceKomodorRoleUpdateRejectsDefaultRoleRename(t *testing.T) {
	var called bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	d := schema.TestResourceDataRaw(t, resourceKomodorRole().Schema, map[string]interface{}{
		"name":       "renamed",
		"is_default": true,
	})
	d.SetId("x")

	diags := resourceKomodorRoleUpdate(context.Background(), d, NewClient("key", srv.URL))
	require.True(t, diags.HasError())
	assert.False(t, called, "default role must not hit the API")
}

func TestResourceKomodorRoleDeleteRejectsDefaultRole(t *testing.T) {
	var called bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	d := schema.TestResourceDataRaw(t, resourceKomodorRole().Schema, map[string]interface{}{
		"name":       "default",
		"is_default": true,
	})
	d.SetId("x")

	diags := resourceKomodorRoleDelete(context.Background(), d, NewClient("key", srv.URL))
	require.True(t, diags.HasError())
	assert.False(t, called, "default role must not hit the API")
}

func TestResourceKomodorRoleReadNormalizesIdForImportByName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"real-id","name":"my-role","isDefault":false}`))
	}))
	defer srv.Close()

	d := schema.TestResourceDataRaw(t, resourceKomodorRole().Schema, map[string]interface{}{})
	d.SetId("my-role")

	diags := resourceKomodorRoleRead(context.Background(), d, NewClient("key", srv.URL))
	require.False(t, diags.HasError(), "%v", diags)
	assert.Equal(t, "real-id", d.Id())
}
