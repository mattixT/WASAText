package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// common media content types and file extensions
const (
	ContentTypeJPEG = "image/jpeg"
	ContentTypePNG  = "image/png"
	ContentTypeGIF  = "image/gif"

	ExtJPG = ".jpg"
	ExtPNG = ".png"
	ExtGIF = ".gif"
	ExtIMG = ".img"
)

// sendMessage handles POST /conversations/:conversationId/messages for sending messages
func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// read conversation id from the path
	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest) // missing conversation ID
		return
	}

	// check content-type if multipart/form-data or application/json
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		// binary file (media)
		const maxMemory = 8 << 20 // 8MB
		if err := r.ParseMultipartForm(maxMemory); err != nil {
			ctx.Logger.WithError(err).Warning("ParseMultipartForm failed")
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		kind := r.FormValue("kind")
		// "photo" and "gif" are the only two accepted formats
		if kind != "photo" && kind != "gif" {
			http.Error(w, "kind must be 'photo' or 'gif'", http.StatusBadRequest)
			return
		}

		// optional caption for the media message
		caption := strings.TrimSpace(r.FormValue("caption"))

		// optional replyToMessageId
		replyToMessageID := r.FormValue("replyToMessageId")

		// extract the file from the form
		file, fh, err := r.FormFile("file")
		if err != nil {
			ctx.Logger.WithError(err).Warning("missing file field in multipart form")
			http.Error(w, "file is required", http.StatusBadRequest)
			return
		}
		defer func() { _ = file.Close() }()

		// detect content type from uploaded file header
		contentType := fh.Header.Get("Content-Type")

		// size limit 5MB, fh is filehandler of the uploaded file
		if fh.Size > 5*1024*1024 {
			http.Error(w, "file too large", http.StatusBadRequest)
			return
		}

		// validate the uploaded file is a supported image
		validImage := regexp.MustCompile(`^image/(jpeg|png|gif)$`)
		if !validImage.MatchString(contentType) {
			http.Error(w, "unsupported file type", http.StatusBadRequest)
			return
		}

		// upload directory
		uploadDir := "public/uploads/messages"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			ctx.Logger.WithError(err).Error("creating upload dir")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// extension
		ext := filepath.Ext(fh.Filename)
		if ext == "" {
			switch contentType {
			case ContentTypeJPEG:
				ext = ExtJPG
			case ContentTypePNG:
				ext = ExtPNG
			case ContentTypeGIF:
				ext = ExtGIF
			default:
				ext = ExtIMG
			}
		}

		// filename: include conv and user
		fname := fmt.Sprintf("c_%s_u_%d_%d%s", convID, GetUserID(r), time.Now().UnixNano(), ext)
		path := filepath.Join(uploadDir, fname)

		// create the file on disk
		out, err := os.Create(path)
		if err != nil {
			ctx.Logger.WithError(err).Error("creating upload file")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		defer func() { _ = out.Close() }()

		if _, err := io.Copy(out, file); err != nil {
			ctx.Logger.WithError(err).Error("saving uploaded file")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// url for public access (served at /uploads/*)
		mediaURL := "/uploads/messages/" + fname

		// insert the media message in the DB
		msg, err := rt.db.CreateMediaMessage(convID, GetUserID(r), mediaURL, kind, caption, replyToMessageID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Conversation not found or access denied", http.StatusNotFound)
				return
			}
			ctx.Logger.WithError(err).Error("sendMessage(media): db error")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// response with created message
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(msg)
		return
	}

	// text message (JSON), not media
	// struct with expected fields
	var body struct {
		Kind    string `json:"kind"`
		Text    string `json:"text"`
		ReplyTo string `json:"replyToMessageId"`
	}

	// populate the struct
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// validate the kind of the message and the content
	if body.Kind != "text" {
		http.Error(w, "Only kind='text' supported for JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		http.Error(w, "Text cannot be empty", http.StatusBadRequest)
		return
	}

	// insert the text message in the DB
	msg, err := rt.db.CreateMessage(convID, GetUserID(r), body.Text, body.ReplyTo)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Conversation not found or access denied", http.StatusNotFound)
			return
		}
		ctx.Logger.WithError(err).Error("sendMessage(text): db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// response with created message
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(msg)
}
