package api

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

type harness struct {
	*testkit.API
	t     *testing.T
	env   *testenv.Env
	authz *testkit.Authz
}

// newHarness grants the seller every permission, and the reader the read ones (orders and items
// of the paris site only).
func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: testkit.NewAuthz()}
	for _, p := range []string{PermProductRead, PermProductCreate, PermProductUpdate, PermProductDelete,
		PermAssetRead, PermAssetCreate, PermAssetUpdate, PermAssetDelete,
		PermPromotionRead, PermPromotionCreate, PermPromotionUpdate, PermPromotionDelete,
		order.PermRead, order.PermCreate, order.PermUpdate, order.PermDelete, order.PermConfirm, order.PermCancel,
		PermItemRead, PermItemUpdate, PermItemUpdateTask, PermItemReportFailure, PermItemPrint, PermDashboardRead} {
		x.authz.Grant(testenv.Seller, p, authzclient.Scope{All: true})
	}
	for _, p := range []string{PermProductRead, PermAssetRead, PermPromotionRead} {
		x.authz.Grant(testenv.Reader, p, authzclient.Scope{All: true})
	}
	for _, p := range []string{PermItemRead, order.PermRead} {
		x.authz.Grant(testenv.Reader, p, authzclient.Scope{Sites: []string{"paris"}})
	}
	h := &Handler{Catalog: env.Catalog, Promotions: env.Promotions, Orders: env.Orders, Production: env.Production,
		Purchasing: env.Purchasing, Dashboard: env.Dashboard, Stock: env.Stock, Authz: x.authz}
	x.API = testkit.NewAPI(t, h.Register)
	return x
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
	return x.Call(http.MethodPost, path, user, &buf, "Content-Type", mw.FormDataContentType())
}

// expect is Expect with out reset first: json.Unmarshal keeps the fields the body omits.
func (x *harness) expect(w *httptest.ResponseRecorder, status int, out any) {
	x.t.Helper()
	if out != nil {
		reflect.ValueOf(out).Elem().SetZero()
	}
	x.Expect(w, status, out)
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}
