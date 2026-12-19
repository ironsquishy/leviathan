package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/ironsquishy/leviathan/internal/mods"
	"github.com/ironsquishy/leviathan/internal/service"
)

// modUploader is what the upload route needs from the servers service.
type modUploader interface {
	UploadMod(ctx context.Context, id int64, name string, r io.Reader) (service.ModFile, error)
}

type modFileResponse struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	ModifiedAt string `json:"modifiedAt"`
}

// handleModUpload saves one file sent as multipart form data in a field
// called "file", e.g. from <input type="file" name="file"> or:
//
//	curl -b cookies -F file=@sodium.jar http://host/api/servers/1/mods
//
// It's plain HTTP rather than GraphQL because GraphQL has no standard way
// to send files.
func handleModUpload(m modUploader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// A form on another site can POST here, and same-site pages could
		// carry the cookie. Browsers always send Origin on POST, so refuse
		// one that isn't this site.
		if !sameOrigin(r) {
			writeJSON(w, http.StatusForbidden, errorResponse{Error: "cross-site upload refused"})
			return
		}

		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid server id"})
			return
		}

		// Cap the whole request a little above the file limit, for the
		// multipart headers. Reading past it fails with *http.MaxBytesError.
		r.Body = http.MaxBytesReader(w, r.Body, mods.MaxFileSize+1<<20)

		// MultipartReader streams: the file goes straight to disk instead
		// of into memory or a temp file first, like ParseMultipartForm does.
		mr, err := r.MultipartReader()
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "expected multipart/form-data"})
			return
		}
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: `missing form field "file"`})
				return
			}
			if err != nil {
				writeUploadError(w, r, err)
				return
			}
			if part.FormName() != "file" {
				continue
			}

			f, err := m.UploadMod(r.Context(), id, part.FileName(), part)
			if err != nil {
				writeUploadError(w, r, err)
				return
			}
			writeJSON(w, http.StatusCreated, modFileResponse{
				Name:       f.Name,
				Size:       f.Size,
				ModifiedAt: f.ModifiedAt.Format(time.RFC3339),
			})
			return
		}
	}
}

// sameOrigin reports whether the request has no Origin header (not a
// browser, e.g. curl) or one whose host is this server's.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host == r.Host
}

// writeUploadError picks the HTTP status for err. Unexpected errors are
// logged and hidden from the client.
func writeUploadError(w http.ResponseWriter, r *http.Request, err error) {
	var tooBig *http.MaxBytesError

	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, service.ErrUnauthenticated):
		status = http.StatusUnauthorized
	case errors.Is(err, service.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, service.ErrServerNotFound):
		status = http.StatusNotFound
	case errors.Is(err, service.ErrNoMods), errors.Is(err, mods.ErrInvalidName):
		status = http.StatusBadRequest
	case errors.Is(err, mods.ErrTooLarge), errors.As(err, &tooBig):
		writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: mods.ErrTooLarge.Error()})
		return
	}

	if status == http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "upload mod", "err", err)
		writeJSON(w, status, errorResponse{Error: "internal error"})
		return
	}
	writeJSON(w, status, errorResponse{Error: err.Error()})
}
