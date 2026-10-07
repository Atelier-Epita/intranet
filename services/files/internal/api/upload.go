package api

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

const (
	// formOverhead is the multipart budget on top of the file size (boundaries, fields).
	formOverhead = 64 << 10
	maxFieldSize = 1024
	maxParts     = 16
)

var (
	errTooLarge  = problem.PayloadTooLarge("file exceeds the size limit")
	errMultipart = problem.BadRequest("invalid_body", "a multipart/form-data body is required")
)

// upload reads the multipart body in memory (no temporary files) within the size limit.
func (h *Handler) upload(c *gin.Context) {
	if c.Request.ContentLength > h.MaxBytes+formOverhead {
		httpx.Fail(c, errTooLarge)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.MaxBytes+formOverhead)
	in, err := h.readForm(c.Request)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f, err := h.Files.Upload(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, f)
}

func (h *Handler) readForm(r *http.Request) (file.Upload, error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return file.Upload{}, errMultipart
	}
	var in file.Upload
	var seenFile bool
	for range maxParts {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			if !seenFile {
				return in, problem.Validation(map[string]string{"file": "required"})
			}
			return in, nil
		}
		if err != nil {
			return in, partError(err)
		}
		if err := h.readPart(part, &in, &seenFile); err != nil {
			return in, err
		}
	}
	return in, problem.BadRequest("invalid_body", "too many form fields")
}

func (h *Handler) readPart(part *multipart.Part, in *file.Upload, seenFile *bool) error {
	defer func() { _ = part.Close() }()
	name := part.FormName()
	if name == "file" {
		if *seenFile {
			return problem.Validation(map[string]string{"file": "single"})
		}
		data, err := io.ReadAll(io.LimitReader(part, h.MaxBytes+1))
		if err != nil {
			return partError(err)
		}
		if int64(len(data)) > h.MaxBytes {
			return errTooLarge
		}
		*seenFile, in.Data, in.Name = true, data, part.FileName()
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(part, maxFieldSize+1))
	if err != nil {
		return partError(err)
	}
	if len(raw) > maxFieldSize {
		return problem.Validation(map[string]string{name: "max"})
	}
	v := strings.TrimSpace(string(raw))
	switch name {
	case "owner":
		in.Owner = v
	case "purpose":
		in.Purpose = v
	case "parents":
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				in.Parents = append(in.Parents, p)
			}
		}
		if len(in.Parents) > file.MaxParents {
			return problem.Validation(map[string]string{"parents": "max"})
		}
	default:
		return problem.Validation(map[string]string{name: "unknown"})
	}
	return nil
}

func partError(err error) error {
	var mbe *http.MaxBytesError
	if errors.As(err, &mbe) {
		return errTooLarge
	}
	return errMultipart.Wrap(err)
}
