package hooks

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDispatchFiresInRegistrationOrder(t *testing.T) {
	h := New()
	var got []int
	h.Add(func(r *http.Request, status int, err error) { got = append(got, 1) })
	h.Add(func(r *http.Request, status int, err error) { got = append(got, 2) })
	h.Add(func(r *http.Request, status int, err error) { got = append(got, 3) })

	h.Dispatch(httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, nil)
	want := []int{1, 2, 3}
	for i, v := range want {
		if got[i] != v {
			t.Fatalf("order mismatch: got %v, want %v", got, want)
		}
	}
}

func TestRemoveRemovesFirstMatchOnly(t *testing.T) {
	h := New()
	fn := func(r *http.Request, status int, err error) {}
	h.Add(fn)
	h.Add(fn)

	if !h.Remove(fn) {
		t.Fatal("Remove reported false for registered hook")
	}
	if got := h.Len(); got != 1 {
		t.Fatalf("Len = %d, want 1", got)
	}
	if h.Remove(fn) != true {
		t.Fatal("second Remove should succeed")
	}
	if h.Remove(fn) {
		t.Fatal("Remove reported true for unregistered hook")
	}
	if got := h.Len(); got != 0 {
		t.Fatalf("Len = %d, want 0", got)
	}
}

func TestRemovedHookNeverFires(t *testing.T) {
	h := New()
	fired := false
	fn := func(r *http.Request, status int, err error) { fired = true }
	h.Add(fn)
	h.Remove(fn)
	h.Dispatch(httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, nil)
	if fired {
		t.Fatal("removed hook fired")
	}
}

func TestDispatchNilReceiver(t *testing.T) {
	var h *Hooks
	h.Dispatch(httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, nil)
}

func TestDispatchSnapshotAllowsReentrantAddRemove(t *testing.T) {
	h := New()
	fired := false
	added := func(r *http.Request, status int, err error) { fired = true }
	first := func(r *http.Request, status int, err error) {
		h.Add(added) // must not deadlock: dispatch runs on a snapshot
		h.Remove(added)
	}
	h.Add(first)
	h.Dispatch(httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, nil)
	if got := h.Len(); got != 1 {
		t.Fatalf("Len = %d, want 1 (only first remains)", got)
	}
	if fired {
		t.Fatal("added hook fired: dispatch must run on the pre-dispatch snapshot")
	}
}

func TestDispatchPassesStatusAndError(t *testing.T) {
	h := New()
	wantErr := errors.New("boom")
	var gotStatus int
	var gotErr error
	h.Add(func(r *http.Request, status int, err error) {
		gotStatus, gotErr = status, err
	})
	h.Dispatch(httptest.NewRequest(http.MethodGet, "/", nil), http.StatusTeapot, wantErr)
	if gotStatus != http.StatusTeapot || gotErr != wantErr {
		t.Fatalf("got (%d, %v), want (%d, %v)", gotStatus, gotErr, http.StatusTeapot, wantErr)
	}
}

func TestResponseWriterStatus(t *testing.T) {
	t.Run("implicit 200 on handler return", func(t *testing.T) {
		w := NewResponseWriter(httptest.NewRecorder())
		if w.Status() != http.StatusOK || w.Written() {
			t.Fatalf("got (%d, %v), want (200, false)", w.Status(), w.Written())
		}
	})
	t.Run("explicit WriteHeader", func(t *testing.T) {
		w := NewResponseWriter(httptest.NewRecorder())
		w.WriteHeader(http.StatusTeapot)
		if w.Status() != http.StatusTeapot || !w.Written() {
			t.Fatalf("got (%d, %v), want (418, true)", w.Status(), w.Written())
		}
	})
	t.Run("first WriteHeader wins", func(t *testing.T) {
		rec := httptest.NewRecorder()
		w := NewResponseWriter(rec)
		w.WriteHeader(http.StatusTeapot)
		w.WriteHeader(http.StatusOK) // superfluous: recorded status unchanged
		if w.Status() != http.StatusTeapot {
			t.Fatalf("Status = %d, want 418", w.Status())
		}
	})
	t.Run("bare Write implies 200", func(t *testing.T) {
		w := NewResponseWriter(httptest.NewRecorder())
		w.Write([]byte("hi"))
		if w.Status() != http.StatusOK || !w.Written() {
			t.Fatalf("got (%d, %v), want (200, true)", w.Status(), w.Written())
		}
	})
}

func TestMiddlewareDispatchesOnSuccess(t *testing.T) {
	h := New()
	var gotStatus int
	var gotErr error
	h.Add(func(r *http.Request, status int, err error) {
		gotStatus, gotErr = status, err
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(context.Background())
	mw := Middleware(h)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	mw.ServeHTTP(httptest.NewRecorder(), req)
	if gotStatus != http.StatusTeapot || gotErr != nil {
		t.Fatalf("got (%d, %v), want (418, nil)", gotStatus, gotErr)
	}
}

func TestMiddlewarePanicPropagatesAndDispatches(t *testing.T) {
	h := New()
	var gotStatus int
	var gotErr error
	h.Add(func(r *http.Request, status int, err error) {
		gotStatus, gotErr = status, err
	})
	want := errors.New("handler boom")
	defer func() {
		rec := recover()
		if rec == nil || !errors.Is(rec.(error), want) {
			t.Fatalf("recover = %v, want %v", rec, want)
		}
		if gotStatus != http.StatusOK {
			t.Fatalf("dispatched status = %d, want 200 (nothing written)", gotStatus)
		}
		if !errors.Is(gotErr, want) {
			t.Fatalf("dispatched err = %v, want %v", gotErr, want)
		}
	}()
	Middleware(h)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(want)
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestMiddlewareWrapsNonErrorPanic(t *testing.T) {
	h := New()
	var gotErr error
	h.Add(func(r *http.Request, status int, err error) { gotErr = err })
	defer func() {
		rec := recover()
		if rec != "boom-string" {
			t.Fatalf("recover = %v, want boom-string", rec)
		}
		if gotErr == nil || gotErr.Error() != "panic: boom-string" {
			t.Fatalf("dispatched err = %v, want wrapped string panic", gotErr)
		}
	}()
	Middleware(h)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom-string")
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestMiddlewareNilRegistrySafe(t *testing.T) {
	mw := Middleware(nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	mw.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}
