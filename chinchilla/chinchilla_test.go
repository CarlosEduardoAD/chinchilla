package chinchilla

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"

)

func TestPassthroughRouting(t *testing.T) {
	m := New()
	m.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		w.Write([]byte("hi"))
	})

	res := httptest.NewRecorder()
	m.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/hello", nil))
	if res.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusTeapot)
	}
	if res.Body.String() != "hi" {
		t.Fatalf("body = %q, want %q", res.Body.String(), "hi")
	}
}

func TestImplementsChiRouter(t *testing.T) {
	var _ chi.Router = New()
}

func TestHookFiresOnCompletedRequest(t *testing.T) {
	m := New()
	var mu sync.Mutex
	var gotStatus int
	var gotPath string
	m.AddHook(func(r *http.Request, status int, err error) {
		mu.Lock()
		defer mu.Unlock()
		gotStatus, gotPath = status, r.URL.Path
	})
	m.Get("/a", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/a", nil))
	mu.Lock()
	defer mu.Unlock()
	if gotStatus != http.StatusCreated || gotPath != "/a" {
		t.Fatalf("hook got (status=%d, path=%q), want (201, /a)", gotStatus, gotPath)
	}
}

func TestRemovedHookNeverFires(t *testing.T) {
	m := New()
	fired := false
	fn := func(r *http.Request, status int, err error) { fired = true }
	m.AddHook(fn)
	if !m.RemoveHook(fn) {
		t.Fatal("RemoveHook reported false for registered hook")
	}

	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if fired {
		t.Fatal("removed hook fired")
	}
}

func TestHookSeesStatusOnNoExplicitWrite(t *testing.T) {
	m := New()
	var gotStatus int
	m.AddHook(func(r *http.Request, status int, err error) { gotStatus = status })
	m.Get("/a", func(w http.ResponseWriter, r *http.Request) {})

	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/a", nil))
	if gotStatus != http.StatusOK {
		t.Fatalf("status = %d, want %d (implicit 200)", gotStatus, http.StatusOK)
	}
}

func TestHookSeesErrorOnPanic(t *testing.T) {
	m := New()
	wantErr := errors.New("boom")
	var gotErr error
	m.AddHook(func(r *http.Request, status int, err error) { gotErr = err })
	m.Get("/a", func(w http.ResponseWriter, r *http.Request) { panic(wantErr) })

	defer func() { recover() }()
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/a", nil))
	if gotErr == nil || gotErr.Error() != "boom" {
		t.Fatalf("hook err = %v, want %v", gotErr, wantErr)
	}
}

func TestHooksRegistryExposure(t *testing.T) {
	m := New()
	if m.Hooks() == nil || m.Hooks().Len() != 0 {
		t.Fatal("Hooks() should expose the internal registry, initially empty")
	}
}
