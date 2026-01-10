package main

import (
	"SOCIAL/internal/store"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
)

// created so that user cannot override db or send unwanted payload like sending created at,postId etc.
type createCommentPayload struct {
	Content string `json:"content" validate:"required,max=1000"`
}

// still need to validate something lke content length
func (app *application) createCommentHandler(w http.ResponseWriter, r *http.Request) {
	var payload createCommentPayload
	err := readJSON(w, r, &payload)
	idParam := chi.URLParam(r, "postID")
	postID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	ctx := r.Context()
	comment := &store.Comment{
		Content: payload.Content,
		UserID:  1, //change after auth
		PostID:  postID,
	}
	//add
	err = app.store.Comments.Create(ctx, comment)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	err = app.jsonResponse(w, http.StatusCreated, comment)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
