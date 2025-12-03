package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// setGroupPhoto handles PUT /conversations/:conversationId/photo
func (rt *_router) setGroupPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// get conversation ID from path
	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// parse multipart form
	const maxMemory = 8 << 20 // 8 MB
	if err := r.ParseMultipartForm(maxMemory); err != nil {
		ctx.Logger.WithError(err).Warning("ParseMultipartForm failed")
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// get file from form
	file, fh, err := r.FormFile("file")
	if err != nil {
		ctx.Logger.WithError(err).Warning("missing file field in multipart form")
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer func() { _ = file.Close() }()

	// set a limit according to the API spec
	if fh.Size > 5*1024*1024 {
		http.Error(w, "file too large", http.StatusBadRequest)
		return
	}

	// read first 512 bytes to sniff content type
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	contentType := http.DetectContentType(buf[:n])
	if seeker, ok := file.(io.ReadSeeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			ctx.Logger.WithError(err).Error("failed to seek to start after content sniff")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	// accept common image types
	validImage := regexp.MustCompile(`^image/(jpeg|png|gif)$`)
	if !validImage.MatchString(contentType) {
		http.Error(w, "unsupported file type", http.StatusBadRequest)
		return
	}

	// ensure upload directory exists
	uploadDir := "public/uploads/groups"
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		ctx.Logger.WithError(err).Error("creating upload dir")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// determine file extension
	ext := filepath.Ext(fh.Filename)
	if ext == "" {
		switch contentType {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/gif":
			ext = ".gif"
		default:
			ext = ".img"
		}
	}

	// create unique filename
	fname := fmt.Sprintf("g_%s_%d%s", convID, time.Now().UnixNano(), ext)
	path := filepath.Join(uploadDir, fname)

	// create file on disk
	out, err := os.Create(path)
	if err != nil {
		ctx.Logger.WithError(err).Error("creating upload file")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer func() { _ = out.Close() }()

	// save uploaded file
	if _, err := io.Copy(out, file); err != nil {
		ctx.Logger.WithError(err).Error("saving uploaded file")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	photoURL := "/public/uploads/groups/" + fname

	// update DB with new group photo URL
	if err := rt.db.SetGroupPhotoURL(convID, GetUserID(r), photoURL); err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// respond with success and photo URL
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := fmt.Fprintf(w, `{"message":"Group photo successfully updated","photoUrl":"%s"}`, photoURL); err != nil {
		ctx.Logger.WithError(err).Error("setGroupPhoto: write response error")
	}
}
