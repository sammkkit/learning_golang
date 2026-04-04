package main

import (
	"net/http"
	"social_go/internal/store"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (app *application) getPostByIdHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	postIDstr := chi.URLParam(r, "postID")
	postID, err := strconv.ParseInt(postIDstr, 10, 64)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}
	post, err := app.store.Posts.GetPostById(ctx, postID)
	if err != nil {
		WriteJsonError(w, http.StatusInternalServerError, "failed to fetch post -> "+err.Error())
		return
	}
	if post == nil {
		WriteJsonError(w, http.StatusNotFound, "post not found")
		return
	}

	WriteJSON(w, http.StatusOK, post)
}

type PostRequest struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	var input PostRequest
	if err := ReadJSON(w, r, &input); err != nil {
		WriteJsonError(w, 400, "invalid json")
		return
	}
	post := &store.Post{
		Title:   input.Title,
		Content: input.Content,
		UserId:  1, // TODO: get from auth
		Tags:    input.Tags,
	}
	ctx := r.Context()
	if err := app.store.Posts.CreatePost(ctx, post); err != nil {
		WriteJsonError(w, 500, "failed to create post-> "+err.Error())
		return
	}
	WriteJSON(w, 201, post)

}
