package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// setMyPhoto manages PUT /me/photo
func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// autentication
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := strconv.Atoi(tokenString)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// parse multipart form (limit memory)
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
	defer file.Close()

	// set a limit according to the API spec
	if fh.Size > 5*1024*1024 {
		http.Error(w, "file too large", http.StatusBadRequest)
		return
	}

	// read first 512 bytes to sniff content type
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	contentType := http.DetectContentType(buf[:n])
	// Reset reader to start
	if seeker, ok := file.(io.ReadSeeker); ok {
		seeker.Seek(0, io.SeekStart)
	} else {
	}

	// accept common image types
	validImage := regexp.MustCompile(`^image/(jpeg|png|gif)$`)
	if !validImage.MatchString(contentType) {
		http.Error(w, "unsupported file type", http.StatusBadRequest)
		return
	}

	// ensure upload directory exists
	uploadDir := "public/uploads/users"
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		ctx.Logger.WithError(err).Error("creating upload dir")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// keep extension only of the filename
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

	fname := fmt.Sprintf("u_%d_%d%s", userID, time.Now().UnixNano(), ext)
	path := filepath.Join(uploadDir, fname)

	// create file on disk
	out, err := os.Create(path)
	if err != nil {
		ctx.Logger.WithError(err).Error("creating upload file")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	// copy file content to disk
	if _, err := io.Copy(out, file); err != nil {
		ctx.Logger.WithError(err).Error("saving uploaded file")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// build URL for stored file (served by static web server). 
	photoURL := "/public/uploads/users/" + fname

	// try to persist in DB
	if err := rt.db.SetUserPhotoURL(userID, photoURL); err != nil {
		ctx.Logger.WithError(err).Error("SetUserPhotoURL: db error")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Profile picture successfully set or updated", "photoUrl": photoURL})
}
