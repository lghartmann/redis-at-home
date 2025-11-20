package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lghartmann/redis-at-home/cmd"
)

const HTTP_PORT = "3000"
const GRPC_PORT = "9090"
const EXPIRE_TIME = 15

func main() {
	redisAtHome := cmd.New(EXPIRE_TIME)
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Pong"))
	})

	r.Post("/set/{collection}/{key}", func(w http.ResponseWriter, r *http.Request) {
		collection := chi.URLParam(r, "collection")
		key := chi.URLParam(r, "key")

		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			resp, _ := json.Marshal(map[string]any{"error": "error parsing body request"})
			w.Write(resp)
		}
		redisAtHome.Set(collection, key, body)
		w.WriteHeader(http.StatusCreated)
	})

	r.Post("/get/{collection}/{key}", func(w http.ResponseWriter, r *http.Request) {
		collection := chi.URLParam(r, "collection")
		key := chi.URLParam(r, "key")

		val, err := redisAtHome.Get(collection, key)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			resp, _ := json.Marshal(map[string]any{"error": "cache not found"})
			w.Write(resp)
		}
		resp, _ := json.Marshal(val)
		w.WriteHeader(http.StatusOK)
		w.Write(resp)
	})

	r.Get("/get-wipe-key", func(w http.ResponseWriter, r *http.Request) {
		key := redisAtHome.RequestWipeKey()

		resp, _ := json.MarshalIndent(map[string]string{
			"key": key,
		}, "", "  ")
		w.WriteHeader(http.StatusOK)
		w.Write(resp)
	})

	r.Post("/confirm-wipe/collection", func(w http.ResponseWriter, r *http.Request) {
		b := cmd.ConfirmCollectionWipeRequest{}

		val, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			resp, _ := json.Marshal(map[string]any{"error": "error parsing body request"})
			w.Write(resp)
		}

		json.Unmarshal(val, &b)
		err = redisAtHome.WipeCollection(b.Collection, b.Key)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			resp, _ := json.Marshal(map[string]any{"error": "error wiping collection"})
			w.Write(resp)
		}
		w.WriteHeader(http.StatusOK)
	})

	r.Post("/confirm-wipe/collection", func(w http.ResponseWriter, r *http.Request) {
		b := cmd.ConfirmWipeRequest{}

		val, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			resp, _ := json.Marshal(map[string]any{"error": "error parsing body request"})
			w.Write(resp)
		}

		json.Unmarshal(val, &b)
		err = redisAtHome.Wipe(b.Key)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			resp, _ := json.Marshal(map[string]any{"error": "error wiping"})
			w.Write(resp)
		}
		w.WriteHeader(http.StatusOK)
	})

	fmt.Printf("Server started at localhost:%s\r\n", HTTP_PORT)
	http.ListenAndServe(fmt.Sprintf(":%s", HTTP_PORT), r)
}
