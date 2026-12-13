package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"uare-go/internal/auth"
	"uare-go/internal/chat"
	"uare-go/internal/database"
	"uare-go/internal/middleware"
	"uare-go/internal/user"
	"uare-go/internal/message"
	"uare-go/internal/ws"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env файл не найден")
	}

	db := database.NewDB()
	defer db.Close()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-change-me"
	}
	auth.InitJWT(jwtSecret)

	userRepo := user.NewRepository(db.User)
	authRepo := auth.NewRepository(db.Auth)
	chatRepo := chat.NewRepository(db.Chat)
	messageRepo := message.NewRepository(db.Message)

	authHandler := auth.NewHandler(authRepo, userRepo)
	userHandler := user.NewHandler(userRepo)
	chatHandler := chat.NewHandler(chatRepo, userRepo)
	
	hub := ws.NewHub()
	messageHandler := message.NewHandler(messageRepo, userRepo, chatRepo, hub)

	mux := http.NewServeMux()

	mux.HandleFunc("/ws", hub.HandleWS)
	mux.HandleFunc("/register", authHandler.Register)
	mux.HandleFunc("/login", authHandler.Login)
	mux.Handle("/me", middleware.AuthMiddleware(authHandler.GetMe))

	mux.HandleFunc("/users/search", middleware.AuthMiddleware(userHandler.SearchUsers).ServeHTTP)
	mux.HandleFunc("/users/", middleware.AuthMiddleware(userHandler.GetProfile).ServeHTTP)


	mux.HandleFunc("/chats/private", middleware.AuthMiddleware(chatHandler.CreatePrivateChat).ServeHTTP)
	mux.HandleFunc("/chats", middleware.AuthMiddleware(chatHandler.ListChats).ServeHTTP)
	mux.HandleFunc("/chats/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/participants") {
			middleware.AuthMiddleware(chatHandler.GetParticipants).ServeHTTP(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/messages") {
			switch r.Method {
			case http.MethodGet:
				middleware.AuthMiddleware(messageHandler.GetMessages).ServeHTTP(w, r)
			case http.MethodPost:
				middleware.AuthMiddleware(messageHandler.CreateMessage).ServeHTTP(w, r)
			default:
				http.Error(w, "Method not allowed", 405)
			}
			return
		}
		http.NotFound(w, r)
	})
	handler := middleware.CORSMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("Server starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}