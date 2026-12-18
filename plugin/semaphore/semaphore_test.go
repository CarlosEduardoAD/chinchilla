package semaphore_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/CarlosEduardoAD/chinchilla/plugin/semaphore"
)

func TestLimitCapsConcurrency(t *testing.T) {
	const limit = 2
	handler := semaphore.Limit(limit)

	var inFlight, maxInFlight int
	var mu sync.Mutex
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		inFlight++
		if inFlight > maxInFlight {
			maxInFlight = inFlight
		}
		mu.Unlock()

		time.Sleep(20 * time.Millisecond)

		mu.Lock()
		inFlight--
		mu.Unlock()
	})

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/", nil)
			handler(next).ServeHTTP(w, r)
		}()
	}
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	if maxInFlight > limit {
		t.Fatalf("max in-flight = %d, want <= %d", maxInFlight, limit)
	}
}

func TestLimitRejectsWhenFull(t *testing.T) {
	handler := semaphore.Limit(1)

	release := make(chan struct{})
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	})

	// Occupy the only slot.
	w1 := httptest.NewRecorder()
	r1 := httptest.NewRequest("GET", "/", nil)
	done := make(chan struct{})
	go func() {
		handler(next).ServeHTTP(w1, r1)
		close(done)
	}()
	time.Sleep(20 * time.Millisecond) // let it acquire

	w2 := httptest.NewRecorder()
	handler(next).ServeHTTP(w2, httptest.NewRequest("GET", "/", nil))
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("rejected status = %d, want %d", w2.Code, http.StatusTooManyRequests)
	}

	close(release)
	<-done
}

func TestLimitCustomStatus(t *testing.T) {
	handler := semaphore.Limit(1, http.StatusServiceUnavailable)

	release := make(chan struct{})
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	})

	w1 := httptest.NewRecorder()
	go handler(next).ServeHTTP(w1, httptest.NewRequest("GET", "/", nil))
	time.Sleep(20 * time.Millisecond)

	w2 := httptest.NewRecorder()
	handler(next).ServeHTTP(w2, httptest.NewRequest("GET", "/", nil))
	if w2.Code != http.StatusServiceUnavailable {
		t.Fatalf("rejected status = %d, want %d", w2.Code, http.StatusServiceUnavailable)
	}

	close(release)
}

func TestNewPanicsOnZero(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New(0) did not panic")
		}
	}()
	semaphore.New(0)
}

func TestStandaloneType(t *testing.T) {
	s := semaphore.New(1)
	if !s.TryAcquire() {
		t.Fatal("first TryAcquire failed")
	}
	if s.TryAcquire() {
		t.Fatal("second TryAcquire should fail when full")
	}
	s.Release()
	if !s.TryAcquire() {
		t.Fatal("TryAcquire after Release failed")
	}
	// Double Release must not corrupt state: it is a no-op beyond the
	// held token, so exactly one slot remains available.
	s.Release()
	s.Release()
	if !s.TryAcquire() {
		t.Fatal("TryAcquire failed after over-release")
	}
	s.Release()
}
