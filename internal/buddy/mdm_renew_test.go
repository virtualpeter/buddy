package buddy

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func startRenewMDMAPI(t *testing.T, posts *int) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "tok", "expires": ""})
	})
	mux.HandleFunc("/api/v4/computers-inventory", func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Query().Get("filter"), "id=in=") {
			http.Error(w, "missing id filter", 400)
			return
		}
		if r.URL.Query().Get("section") != "GENERAL" {
			http.Error(w, "missing section", 400)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"totalCount": 3,
			"results": []map[string]any{
				{"id": "1", "udid": "UDID-1"},
				{"id": "2", "udid": "UDID-2"},
				{"id": "3", "udid": ""},
			},
		})
	})
	mux.HandleFunc("/api/v2/mobile-devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		switch id {
		case "7":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "7", "udid": "MOBILE-7"})
		case "8":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "8", "udid": ""})
		default:
			http.Error(w, "missing", 404)
		}
	})
	mux.HandleFunc("/api/v1/mdm/renew-profile", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		*posts++
		body, _ := io.ReadAll(r.Body)
		var got renewMDMBody
		if err := json.Unmarshal(body, &got); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if len(got.UDIDs) < 1 {
			http.Error(w, "empty", 400)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"udidsNotProcessed": map[string]any{"udids": []string{got.UDIDs[len(got.UDIDs)-1]}},
		})
	})
	mux.HandleFunc("/api/v1/mdm-renewal/device-common-details/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "missing" {
			http.Error(w, "none", 404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"clientManagementId": r.PathValue("id"),
			"mdmProfileNeedsRenewalDueToDeviceIdentityCertExpiring": true,
		})
	})
	mux.HandleFunc("/api/v1/mdm-renewal/renewal-strategies/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "clean" {
			http.Error(w, "none", 404)
			return
		}
		_ = json.NewEncoder(w).Encode([]any{
			map[string]any{"error": map[string]any{"mdmRenewalErrorType": "CHECK_IN_ERROR"}, "strategies": []any{}},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	SetActiveConfig(ConfigFromCredentialMap("renew-test", map[string]CredentialConfig{
		"renew-test": {URL: srv.URL, Auth: AuthConfig{Type: "basic", Username: "u", Password: "p"}},
	}))
	clearCredAuthCache()
	t.Cleanup(func() {
		clearCredAuthCache()
		SetActiveConfig(nil)
	})
	return "renew-test"
}

func TestRenewMDMProfileOnePost(t *testing.T) {
	var posts int
	cred := startRenewMDMAPI(t, &posts)
	missed, err := RenewMDMProfile(cred, Opts{SkipConfirm: true}, []string{" UDID-1 ", "UDID-1", "UDID-2"}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if posts != 1 {
		t.Fatalf("posts=%d", posts)
	}
	if len(missed) != 1 || missed[0] != "UDID-2" {
		t.Fatalf("missed=%v", missed)
	}
}

func TestComputerRenewMDMResolvesThenPostsOnce(t *testing.T) {
	var posts int
	cred := startRenewMDMAPI(t, &posts)
	missed, err := ComputerRenewMDM(cred, Opts{SkipConfirm: true}, []int{1, 2, 1}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if posts != 1 {
		t.Fatalf("posts=%d", posts)
	}
	if len(missed) != 1 || missed[0] != "UDID-2" {
		t.Fatalf("missed=%v", missed)
	}
	posts = 0
	if _, err := ComputerRenewMDM(cred, Opts{SkipConfirm: true}, []int{3}, slog.Default()); err == nil || !strings.Contains(err.Error(), "no udid") {
		t.Fatalf("empty udid: %v", err)
	}
	if posts != 0 {
		t.Fatalf("posted despite missing udid: %d", posts)
	}
	if _, err := ComputerRenewMDM(cred, Opts{SkipConfirm: true}, []int{9}, slog.Default()); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing computer: %v", err)
	}
	if posts != 0 {
		t.Fatalf("posted despite missing computer: %d", posts)
	}
}

func TestMobileRenewMDMResolvesThenPostsOnce(t *testing.T) {
	var posts int
	cred := startRenewMDMAPI(t, &posts)
	missed, err := MobileDeviceRenewMDM(cred, Opts{SkipConfirm: true}, []int{7}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if posts != 1 || len(missed) != 1 || missed[0] != "MOBILE-7" {
		t.Fatalf("posts=%d missed=%v", posts, missed)
	}
	posts = 0
	if _, err := MobileDeviceRenewMDM(cred, Opts{SkipConfirm: true}, []int{8}, slog.Default()); err == nil || !strings.Contains(err.Error(), "no udid") {
		t.Fatalf("empty udid: %v", err)
	}
	if posts != 0 {
		t.Fatalf("posted despite missing udid: %d", posts)
	}
}

func TestMDMRenewalStatusReads(t *testing.T) {
	var posts int
	cred := startRenewMDMAPI(t, &posts)
	details, err := MDMRenewalDetails(cred, "mgmt-1")
	if err != nil {
		t.Fatal(err)
	}
	if details["clientManagementId"] != "mgmt-1" || details["mdmProfileNeedsRenewalDueToDeviceIdentityCertExpiring"] != true {
		t.Fatalf("details=%v", details)
	}
	if got, err := MDMRenewalDetails(cred, "missing"); err != nil || got != nil {
		t.Fatalf("404 details=%v err=%v", got, err)
	}
	rows, err := MDMRenewalStrategies(cred, "mgmt-1")
	if err != nil || len(rows) != 1 {
		t.Fatalf("strategies=%v err=%v", rows, err)
	}
	rows, err = MDMRenewalStrategies(cred, "clean")
	if err != nil || len(rows) != 0 {
		t.Fatalf("404 strategies=%v err=%v", rows, err)
	}
}
