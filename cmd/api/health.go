package main

import "net/http"

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"status": "available",
	}
	WriteJSON(w, http.StatusOK, data)
}
