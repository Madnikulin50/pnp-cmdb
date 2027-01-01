package api

// Тест маршрутов permit агента CMDB (specs/010 US3): защищённые операции без
// permit → 403 до бизнес-обработчика; с permit → проходят; probe отвечает.

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	sdk "github.com/madnikulin50/pnp-agent-sdk"
)

func issueTestPermit(t *testing.T, secret, handle, method, path, ns string, body []byte) string {
	t.Helper()
	key := sdk.DeriveLeaseKey(secret)
	bh := ""
	if body != nil {
		sum := sha256.Sum256(body)
		bh = hex.EncodeToString(sum[:])
	}
	var jti [16]byte
	_, _ = rand.Read(jti[:])
	now := time.Now().UTC()
	payload, _ := json.Marshal(map[string]any{
		"v": 1, "h": handle, "m": method, "p": path, "ns": ns, "bh": bh, "st": false,
		"iat": now.Unix(), "exp": now.Unix() + 120, "jti": hex.EncodeToString(jti[:]),
	})
	pB64 := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("LICLEASE1." + pB64))
	return "LICLEASE1." + pB64 + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func TestLicenseRoutesPermit(t *testing.T) {
	t.Setenv("AGENT_LICENSE_REQUIRED", "true")
	t.Setenv("AGENT_SHARED_SECRET", "cmdb-test-secret")
	t.Setenv("LICENSE_LEASE_SECRET", "")

	h := &Handler{}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					w.WriteHeader(http.StatusTeapot)
				}
			}()
			next.ServeHTTP(w, req)
		})
	})
	h.Mount(r)

	// POST /scan без permit → 403, бизнес-обработчик не вызывается.
	req := httptest.NewRequest(http.MethodPost, "/scan", bytes.NewReader([]byte(`{"cidr":"10.0.0.0/24"}`)))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("no permit: %d %s", rr.Code, rr.Body.String())
	}

	// С permit (путь /scan, тело-хеш) → проходит guard (агент не настроен —
	// важно, что НЕ 403 permit).
	body := []byte(`{"cidr":"10.0.0.0/24"}`)
	permit := issueTestPermit(t, "cmdb-test-secret", "cmdb", "POST", "/scan", "", body)
	req = httptest.NewRequest(http.MethodPost, "/scan", bytes.NewReader(body))
	req.Header.Set(sdk.LicenseLeaseHeader, permit)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code == http.StatusForbidden {
		t.Fatalf("permit must pass guard: %s", rr.Body.String())
	}

	// DELETE /devices/{id} — тоже под guard: без permit 403.
	req = httptest.NewRequest(http.MethodDelete, "/devices/55", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("delete without permit: %d", rr.Code)
	}

	// GET /scans — открыт.
	req = httptest.NewRequest(http.MethodGet, "/scans", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code == http.StatusForbidden {
		t.Fatal("list scans must be open")
	}

	// Probe: без permit → 403 license_lease_required; с permit → 200 ok.
	req = httptest.NewRequest(http.MethodPost, "/license-lease/verify", bytes.NewReader([]byte(`{}`)))
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("probe without permit: %d", rr.Code)
	}
	pbody := []byte(`{}`)
	ppermit := issueTestPermit(t, "cmdb-test-secret", "cmdb", "POST", "/license-lease/verify", "", pbody)
	req = httptest.NewRequest(http.MethodPost, "/license-lease/verify", bytes.NewReader(pbody))
	req.Header.Set(sdk.LicenseLeaseHeader, ppermit)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"ok":true`)) {
		t.Fatalf("probe with permit: %d %s", rr.Code, rr.Body.String())
	}
}
