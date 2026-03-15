package server

import (
	"net/http"

	"practice5/internal/handler"
)

func New(userHandler *handler.UserHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/users/cursor", userHandler.GetUsersCursor)
	mux.HandleFunc("/users/common-friends", userHandler.GetCommonFriends)
	mux.HandleFunc("/users/friends", userHandler.PostFriendship)
	mux.HandleFunc("/users", userHandler.GetUsers)
	mux.HandleFunc("/users/", userHandler.UsersByIDRouter)
	return mux
}
