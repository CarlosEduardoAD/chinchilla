// Package json is a plugin exposing the encoding/json API as a drop-in
// binder. Every exported symbol mirrors the standard library signature
// exactly, so code can switch between this package and encoding/json (or a
// third-party lib) by changing the import path alone.
package json

import (
	"encoding/json"
	"io"
	"net/http"
)

// Unmarshal parses the JSON-encoded data and stores the result in v.
// Signature-compatible with [json.Unmarshal].
func Unmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }

// Marshal returns the JSON encoding of v.
// Signature-compatible with [json.Marshal].
func Marshal(v any) ([]byte, error) { return json.Marshal(v) }

// MarshalIndent is like Marshal but indents the output.
// Signature-compatible with [json.MarshalIndent].
func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	return json.MarshalIndent(v, prefix, indent)
}

// Valid reports whether data is well-formed JSON.
// Signature-compatible with [json.Valid].
func Valid(data []byte) bool { return json.Valid(data) }

// MustMarshal is like Marshal but panics on error. Not in encoding/json:
// convenience for values that are statically known to be encodable
// (structs with basic fields, maps with string keys, ...). Use Marshal
// when the value comes from untrusted input.
func MustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic("github.com/CarlosEduardoAD/chinchilla/plugin/json: MustMarshal: " + err.Error())
	}
	return b
}

// Decoder reads JSON values from an input stream, typically a request body.
// Signature-compatible with [json.Decoder].
type Decoder = json.Decoder

// Encoder writes JSON values to an output stream, typically a response
// writer. Signature-compatible with [json.Encoder].
type Encoder = json.Encoder

// NewDecoder returns a Decoder reading from r, e.g. r.Body.
// Signature-compatible with [json.NewDecoder].
func NewDecoder(r io.Reader) *Decoder { return json.NewDecoder(r) }

// NewEncoder returns an Encoder writing to w, e.g. the http.ResponseWriter.
// Signature-compatible with [json.NewEncoder].
func NewEncoder(w io.Writer) *Encoder { return json.NewEncoder(w) }

// Write encodes v as JSON into w with application/json content type.
// Convenience binder: uses Marshal so it fails before touching the
// response if v is not encodable.
func Write(w http.ResponseWriter, v any) error {
	b, err := Marshal(v)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(b)
	return err
}

// Decode reads a single JSON value from r.Body into v. Convenience binder
// for handlers that only need one value. The caller decides how to map the
// error (e.g. io.EOF -> 400).
func Decode(r *http.Request, v any) error {
	d := NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// Read reads a single JSON value from r.Body into v and writes v back to
// w as a JSON echo. Intended for examples and tests.
func Read(w http.ResponseWriter, r *http.Request, v any) error {
	if err := Decode(r, v); err != nil {
		return err
	}
	return Write(w, v)
}
