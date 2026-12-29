package komodor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestKlaudiaSkillCreateEnabled(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config map[string]interface{}
		want   bool
	}{
		{"disabled", map[string]interface{}{"is_enabled": false}, false},
		{"enabled", map[string]interface{}{"is_enabled": true}, true},
		{"default", map[string]interface{}{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceKomodorKlaudiaSkill().Schema, tc.config)
			skill := Skill{ID: "skill-1", IsEnabled: true}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPut {
					var req UpdateSkillRequest
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IsEnabled == nil || tc.want {
						t.Errorf("unexpected skill update: %+v, err: %v", req, err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					skill.IsEnabled = *req.IsEnabled
				}
				_ = json.NewEncoder(w).Encode(skill)
			}))
			defer server.Close()

			if diags := resourceKlaudiaSkillCreate(t.Context(), d, NewClient("test", server.URL)); diags.HasError() {
				t.Fatal(diags)
			}
			if got := d.Get("is_enabled"); got != tc.want {
				t.Errorf("is_enabled = %v, want %v", got, tc.want)
			}
		})
	}
}
