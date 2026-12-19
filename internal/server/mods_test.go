package server

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ironsquishy/leviathan/internal/mods"
	"github.com/ironsquishy/leviathan/internal/service"
)

// fakeUploader records the upload, or fails with err.
type fakeUploader struct {
	err      error
	gotID    int64
	gotName  string
	gotBytes string
}

func (f *fakeUploader) UploadMod(ctx context.Context, id int64, name string, r io.Reader) (service.ModFile, error) {
	if f.err != nil {
		return service.ModFile{}, f.err
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return service.ModFile{}, err
	}
	f.gotID, f.gotName, f.gotBytes = id, name, string(b)
	return service.ModFile{Name: name, Size: int64(len(b)), ModifiedAt: time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)}, nil
}

// multipartBody builds a form with one file in field.
func multipartBody(t *testing.T, field, filename, content string) (io.Reader, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, filename)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte(content))
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, mw.FormDataContentType()
}

func TestModUpload(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		field    string
		origin   string
		err      error
		wantCode int
		wantBody string
	}{
		{name: "saved", path: "/api/servers/1/mods", field: "file", wantCode: http.StatusCreated, wantBody: `"name":"sodium.jar","size":3`},
		{name: "same-site browser", path: "/api/servers/1/mods", field: "file", origin: "http://example.com", wantCode: http.StatusCreated},
		{name: "other site", path: "/api/servers/1/mods", field: "file", origin: "https://evil.test", wantCode: http.StatusForbidden},
		{name: "bad id", path: "/api/servers/abc/mods", field: "file", wantCode: http.StatusBadRequest},
		{name: "wrong field", path: "/api/servers/1/mods", field: "upload", wantCode: http.StatusBadRequest, wantBody: `missing form field`},
		{name: "not logged in", path: "/api/servers/1/mods", field: "file", err: service.ErrUnauthenticated, wantCode: http.StatusUnauthorized},
		{name: "no permission", path: "/api/servers/1/mods", field: "file", err: service.ErrForbidden, wantCode: http.StatusForbidden},
		{name: "unknown server", path: "/api/servers/1/mods", field: "file", err: service.ErrServerNotFound, wantCode: http.StatusNotFound},
		{name: "game without mods", path: "/api/servers/1/mods", field: "file", err: service.ErrNoMods, wantCode: http.StatusBadRequest},
		{name: "bad name", path: "/api/servers/1/mods", field: "file", err: mods.ErrInvalidName, wantCode: http.StatusBadRequest},
		{name: "too large", path: "/api/servers/1/mods", field: "file", err: mods.ErrTooLarge, wantCode: http.StatusRequestEntityTooLarge},
		{name: "unexpected error is hidden", path: "/api/servers/1/mods", field: "file", err: io.ErrUnexpectedEOF, wantCode: http.StatusInternalServerError, wantBody: `internal error`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			up := &fakeUploader{err: tc.err}
			h := New(Deps{DB: fakeDB{}, Docker: fakeDB{}, Auth: fakeAuth{}, GraphQL: okHandler, Mods: up})

			body, contentType := multipartBody(t, tc.field, "sodium.jar", "jar")
			req := httptest.NewRequest(http.MethodPost, tc.path, body)
			req.Header.Set("Content-Type", contentType)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.wantCode, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body = %s, want it to contain %s", rec.Body, tc.wantBody)
			}
			if tc.wantCode == http.StatusCreated && (up.gotID != 1 || up.gotName != "sodium.jar" || up.gotBytes != "jar") {
				t.Fatalf("uploader got id %d, name %q, bytes %q", up.gotID, up.gotName, up.gotBytes)
			}
		})
	}
}

func TestModUploadNotMultipart(t *testing.T) {
	h := New(Deps{DB: fakeDB{}, Docker: fakeDB{}, Auth: fakeAuth{}, GraphQL: okHandler, Mods: &fakeUploader{}})
	req := httptest.NewRequest(http.MethodPost, "/api/servers/1/mods", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}
