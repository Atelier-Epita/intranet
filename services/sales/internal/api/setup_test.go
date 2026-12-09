package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

type harness struct {
	t     *testing.T
	env   *testenv.Env
	authz *testenv.Authz
	srv   http.Handler
}

// newHarness grants the seller all catalogue permissions and the reader the read ones.
func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: testenv.NewAuthz()}
	x.authz.Grant(testenv.Seller, PermProductRead, PermProductCreate, PermProductUpdate, PermProductDelete,
		PermAssetRead, PermAssetCreate, PermAssetUpdate, PermAssetDelete)
	x.authz.Grant(testenv.Reader, PermProductRead, PermAssetRead)
	x.authz.Grant(testenv.Seller, PermPromotionRead, PermPromotionCreate, PermPromotionUpdate, PermPromotionDelete,
		order.PermRead, order.PermCreate, order.PermUpdate, order.PermDelete, order.PermConfirm, order.PermCancel)
	x.authz.Grant(testenv.Reader, PermPromotionRead)
	x.authz.Grant(testenv.Seller, PermItemRead, PermItemUpdate, PermItemUpdateTask, PermItemReportFailure, PermItemPrint, PermDashboardRead)
	x.authz.GrantOn(testenv.Reader, "paris", PermItemRead)
	x.authz.GrantOn(testenv.Reader, "paris", order.PermRead)
	s := httpx.New(config.Common{Service: "sales", Env: config.EnvTest}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		if u := c.GetHeader("X-Test-User"); u != "" {
			p = principal.Principal{ID: u, Kind: principal.KindUser}
		}
		c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), p))
	})
	(&Handler{Catalog: env.Catalog, Promotions: env.Promotions, Orders: env.Orders, Production: env.Production, Purchasing: env.Purchasing, Dashboard: env.Dashboard, Stock: env.Stock, Authz: x.authz}).Register(s.Engine)
	x.srv = s.Engine
	return x
}

func (x *harness) do(req *http.Request, user string) *httptest.ResponseRecorder {
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	w := httptest.NewRecorder()
	x.srv.ServeHTTP(w, req)
	return w
}

// call performs a JSON request as user ("" for anonymous).
func (x *harness) call(method, path, user string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	return x.do(req, user)
}

// upload posts a CSV file in the multipart field "file".
func (x *harness) upload(path, user, csv string) *httptest.ResponseRecorder {
	x.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "produits.csv")
	if err != nil {
		x.t.Fatal(err)
	}
	_, _ = fw.Write([]byte(csv))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return x.do(req, user)
}

// expect fails unless the response has the given status, and decodes the body into out, which
// is reset first: json.Unmarshal keeps the fields and elements the body omits (omitempty).
func (x *harness) expect(w *httptest.ResponseRecorder, status int, out any) {
	x.t.Helper()
	if w.Code != status {
		x.t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body)
	}
	if out != nil {
		reflect.ValueOf(out).Elem().SetZero()
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			x.t.Fatal(err)
		}
	}
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}
