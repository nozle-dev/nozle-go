package nozle_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	nozle "github.com/nozle-dev/nozle-go"
)

func plansServer(t *testing.T, total int) (*httptest.Server, *int32) {
	t.Helper()
	var calls int32
	pages := (total + 99) / 100
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.URL.Query().Get("per_page") != "100" {
			t.Errorf("per_page = %q", r.URL.Query().Get("per_page"))
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		var items []string
		for i := (page - 1) * 100; i < total && i < page*100; i++ {
			items = append(items, fmt.Sprintf(`{"code":"p%d"}`, i))
		}
		next := "null"
		if page < pages {
			next = strconv.Itoa(page + 1)
		}
		fmt.Fprintf(w, `{"plans":[%s],"meta":{"next_page":%s}}`, strings.Join(items, ","), next)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestClient_PlansFollowsEveryPage(t *testing.T) {
	for _, tc := range []struct{ total, calls int }{{130, 2}, {100, 1}, {0, 1}} {
		srv, calls := plansServer(t, tc.total)
		plans, err := nozle.New("sk_test-key", nozle.WithBaseURL(srv.URL)).Plans(context.Background())
		if err != nil {
			t.Fatalf("total %d: %v", tc.total, err)
		}
		if len(plans) != tc.total || int(*calls) != tc.calls {
			t.Errorf("total %d: got %d plans in %d calls, want %d in %d", tc.total, len(plans), *calls, tc.total, tc.calls)
		}
	}
}

func TestClient_PlansStopsWhenNextPageDoesNotAdvance(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Write([]byte(`{"plans":[{"code":"a"}],"meta":{"next_page":1}}`))
	}))
	defer srv.Close()
	plans, err := nozle.New("sk_test-key", nozle.WithBaseURL(srv.URL)).Plans(context.Background())
	if err != nil || len(plans) != 1 || calls != 1 {
		t.Fatalf("plans=%d calls=%d err=%v", len(plans), calls, err)
	}
}

func TestClient_PlansErrorsPastPageCap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		fmt.Fprintf(w, `{"plans":[],"meta":{"next_page":%d}}`, page+1)
	}))
	defer srv.Close()
	if _, err := nozle.New("sk_test-key", nozle.WithBaseURL(srv.URL)).Plans(context.Background()); err == nil {
		t.Fatal("expected error past the page cap")
	}
}
