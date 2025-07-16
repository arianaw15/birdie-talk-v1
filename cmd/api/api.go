package api

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/arianaw15/birdie-talk/service/birds"
	"github.com/arianaw15/birdie-talk/service/user"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

type APIServer struct {
	addr string
	db   *sql.DB
}

func NewAPIServer(addr string, db *sql.DB) *APIServer {
	return &APIServer{
		addr: addr,
		db:   db,
	}
}

func (s *APIServer) Run() error {
	router := mux.NewRouter()
	subrouter := router.PathPrefix("/api/v1").Subrouter()

	userStore := user.NewStore(s.db)
	userHandler := user.NewHandler(userStore)
	userHandler.RegisterRoutes(subrouter)
	birdStore := birds.NewStore(s.db)
	birdHandler := birds.NewHandler(birdStore)
	birdHandler.RegisterRoutes(subrouter)

	log.Println("Running API server on", s.addr)
	return http.ListenAndServe(s.addr, handlers.CORS(handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"}), handlers.AllowedMethods([]string{"GET", "POST", "PUT", "HEAD", "OPTIONS"}), handlers.AllowedOrigins([]string{"*"}))(router))
}
