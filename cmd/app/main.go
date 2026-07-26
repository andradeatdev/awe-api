package main

import (
	"awe-api/internal/config"
	"awe-api/internal/database"
	"awe-api/internal/feat/user"
	"awe-api/pkg/password"
	"fmt"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.MustLoad()
	fmt.Printf("%+v\n", cfg)

	db := database.NewSqlite()
	fmt.Printf("%+v\n", db)

	hasher := password.NewHasher(cfg.Secret, bcrypt.DefaultCost)

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, world!")
	})

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo, hasher)
	userHandler := user.NewHandler(userService)
	user.RegisterRoutes(mux, userHandler)

	err := http.ListenAndServe(fmt.Sprintf(":%s", cfg.Server.Port), mux)
	if err != nil {
		panic(err)
	} else {
		fmt.Println("Listening on port:", cfg.Server.Port)
	}
}
