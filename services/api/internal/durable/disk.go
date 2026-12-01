// Package durable provides atomic snapshots for the single-process profile.
package durable

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
)

func init() {
	gob.Register(map[string]any{})
	gob.Register([]any{})
	gob.Register([]string{})
}

type Disk struct {
	path   string
	fields map[string]any
	mu     sync.Mutex
}

// Fields binds exported domain fields without copying synchronization primitives.
func Fields(prefix string, value any) map[string]any {
	out := map[string]any{}
	v := reflect.ValueOf(value).Elem()
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if f.PkgPath != "" || f.Type.PkgPath() == "sync" {
			continue
		}
		out[prefix+"."+f.Name] = v.Field(i).Addr().Interface()
	}
	return out
}
func Open(path string, fields map[string]any) (*Disk, error) {
	d := &Disk{path: path, fields: fields}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	if err = d.restore(data); err != nil {
		return nil, fmt.Errorf("invalid state file: %w", err)
	}
	return d, nil
}
func (d *Disk) snapshot() ([]byte, error) {
	values := map[string][]byte{}
	for name, ptr := range d.fields {
		var b bytes.Buffer
		if err := gob.NewEncoder(&b).Encode(ptr); err != nil {
			return nil, fmt.Errorf("encode %s: %w", name, err)
		}
		values[name] = b.Bytes()
	}
	var out bytes.Buffer
	err := gob.NewEncoder(&out).Encode(values)
	return out.Bytes(), err
}
func (d *Disk) restore(data []byte) error {
	var values map[string][]byte
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&values); err != nil {
		return err
	}
	decoded := map[string]reflect.Value{}
	for name, ptr := range d.fields {
		if raw, ok := values[name]; ok {
			next := reflect.New(reflect.TypeOf(ptr).Elem())
			if err := gob.NewDecoder(bytes.NewReader(raw)).Decode(next.Interface()); err != nil {
				return err
			}
			decoded[name] = next.Elem()
		}
	}
	for name, value := range decoded {
		reflect.ValueOf(d.fields[name]).Elem().Set(value)
	}
	return nil
}
func (d *Disk) save() error {
	data, err := d.snapshot()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(d.path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(d.path), ".state-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp, d.path)
	}
	if err == nil && runtime.GOOS != "windows" {
		if dir, e := os.Open(filepath.Dir(d.path)); e == nil {
			err = dir.Sync()
			dir.Close()
		}
	}
	return err
}

type response struct {
	target   http.ResponseWriter
	disk     *Disk
	header   http.Header
	body     bytes.Buffer
	code     int
	streamed bool
	failed   bool
}

func (r *response) Header() http.Header { return r.header }
func (r *response) WriteHeader(code int) {
	if r.code == 0 {
		r.code = code
	}
}
func (r *response) Write(p []byte) (int, error) {
	if r.code == 0 {
		r.code = 200
	}
	return r.body.Write(p)
}
func (r *response) send() {
	for k, v := range r.header {
		r.target.Header()[k] = v
	}
	if !r.streamed {
		r.target.WriteHeader(r.code)
		r.streamed = true
	}
	r.target.Write(r.body.Bytes())
	r.body.Reset()
}
func (r *response) Flush() {
	if r.failed {
		return
	}
	if err := r.disk.save(); err != nil {
		r.failed = true
		return
	}
	r.send()
	if f, ok := r.target.(http.Flusher); ok {
		f.Flush()
	}
}
func (d *Disk) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// WebSocket snapshots only read state; mutations are HTTP transactions.
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			next.ServeHTTP(w, r)
			return
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		before, err := d.snapshot()
		if err != nil {
			http.Error(w, "state unavailable", 503)
			return
		}
		out := &response{target: w, disk: d, header: make(http.Header)}
		next.ServeHTTP(out, r)
		if out.code == 0 {
			out.code = 200
		}
		if out.code >= 400 {
			_ = d.restore(before)
		}
		if out.code < 400 && r.Method != "OPTIONS" {
			if err = d.save(); err != nil || out.failed {
				_ = d.restore(before)
				if !out.streamed {
					http.Error(w, "state commit failed", 503)
				}
				return
			}
		}
		out.send()
	})
}
