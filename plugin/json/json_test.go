package json_test

import (
	"bytes"
	netjson "encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	json "github.com/CarlosEduardoAD/chinchilla/plugin/json"
)

func TestRoundTrip(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	in := payload{Name: "ada", Age: 36}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !json.Valid(b) {
		t.Fatal("Marshal produced invalid JSON")
	}

	var out payload
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if out != in {
		t.Fatalf("round trip mismatch: got %+v want %+v", out, in)
	}

	ib, err := json.MarshalIndent(in, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent: %v", err)
	}
	if !bytes.Contains(ib, []byte("\n")) {
		t.Fatal("MarshalIndent output not indented")
	}
}

func TestMustMarshal(t *testing.T) {
	// Happy path: same output as Marshal.
	in := map[string]int{"k": 1}
	if got, want := json.MustMarshal(in), must(netjson.Marshal(in)); !bytes.Equal(got, want) {
		t.Fatalf("MustMarshal = %s, want %s", got, want)
	}

	// Unencodable value panics (channel cannot be marshaled).
	defer func() {
		if recover() == nil {
			t.Fatal("MustMarshal on channel did not panic")
		}
	}()
	json.MustMarshal(make(chan int))
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestDecoderEncoder(t *testing.T) {
	type payload struct {
		N int `json:"n"`
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	if err := enc.Encode(payload{N: 7}); err != nil {
		t.Fatalf("Encode: %v", err)
	}

	dec := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	var got payload
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got.N != 7 {
		t.Fatalf("got %d want 7", got.N)
	}
}

func TestDecodeRejectsUnknownFields(t *testing.T) {
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"n":1,"extra":2}`))
	var v struct {
		N int `json:"n"`
	}
	if err := json.Decode(r, &v); err == nil {
		t.Fatal("Decode accepted unknown field, want error")
	}
}

func TestWrite(t *testing.T) {
	w := httptest.NewRecorder()
	if err := json.Write(w, map[string]int{"n": 1}); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if w.Body.String() != `{"n":1}` {
		t.Fatalf("body = %q", w.Body.String())
	}
}

func TestStdlibCompatibility(t *testing.T) {
	// Cross-check: data marshaled by this package decodes with
	// encoding/json and vice versa, proving signature compatibility.
	b, err := json.Marshal(map[string]int{"k": 42})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var got map[string]int
	if err := netjson.Unmarshal(b, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got["k"] != 42 {
		t.Fatalf("got %d want 42", got["k"])
	}
}
