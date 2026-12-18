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
	"uare-go/internal/file"
	"uare-go/internal/message"
	"uare-go/internal/middleware"
	"uare-go/internal/user"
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
	fileRepo := file.NewRepository(db.File)

	authHandler := auth.NewHandler(authRepo, userRepo)
	userHandler := user.NewHandler(userRepo)
	chatHandler := chat.NewHandler(chatRepo, userRepo)
	fileHandler := file.NewHandler(fileRepo)

	hub := ws.NewHub()
	messageHandler := message.NewHandler(messageRepo, userRepo, chatRepo, fileRepo, hub)

	mux := http.NewServeMux()

	os.MkdirAll("./uploads/files", 0755)
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	mux.HandleFunc("/files/upload", middleware.AuthMiddleware(fileHandler.Upload).ServeHTTP)
	mux.HandleFunc("/files/", middleware.AuthMiddleware(fileHandler.Download).ServeHTTP)

	mux.HandleFunc("/ws", hub.HandleWS)
	mux.HandleFunc("/register", authHandler.Register)
	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			middleware.AuthMiddleware(authHandler.GetMe).ServeHTTP(w, r)
		case http.MethodPatch:
			middleware.AuthMiddleware(userHandler.UpdateProfile).ServeHTTP(w, r)
		default:
			http.Error(w, "Method not allowed", 405)
		}
	})
	mux.HandleFunc("/me/password", middleware.AuthMiddleware(authHandler.ChangePassword).ServeHTTP)

	mux.HandleFunc("/users/search", middleware.AuthMiddleware(userHandler.SearchUsers).ServeHTTP)
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/users/")
		if path == "me" {
			switch r.Method {
			case http.MethodGet:
				middleware.AuthMiddleware(userHandler.GetMe).ServeHTTP(w, r)
			case http.MethodPut:
				middleware.AuthMiddleware(userHandler.UpdateProfile).ServeHTTP(w, r)
			default:
				http.Error(w, "Method not allowed", 405)
			}
			return
		}
		if r.Method == http.MethodGet {
			middleware.AuthMiddleware(userHandler.GetProfile).ServeHTTP(w, r)
		} else {
			http.Error(w, "Method not allowed", 405)
		}
	})
	mux.HandleFunc("/chats/private", middleware.AuthMiddleware(chatHandler.CreatePrivateChat).ServeHTTP)
	mux.HandleFunc("/chats/group", middleware.AuthMiddleware(chatHandler.CreateGroup).ServeHTTP)
	mux.HandleFunc("/chats", middleware.AuthMiddleware(chatHandler.ListChats).ServeHTTP)
	mux.HandleFunc("/chats/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/participants") {
			middleware.AuthMiddleware(chatHandler.GetParticipants).ServeHTTP(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/members") {
			if r.Method == http.MethodPost {
				middleware.AuthMiddleware(chatHandler.AddMember).ServeHTTP(w, r)
			} else {
				http.Error(w, "Method not allowed", 405)
			}
			return
		}
		if strings.Contains(r.URL.Path, "/members/") {
			if r.Method == http.MethodDelete {
				middleware.AuthMiddleware(chatHandler.RemoveMember).ServeHTTP(w, r)
			} else {
				http.Error(w, "Method not allowed", 405)
			}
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
		if r.Method == http.MethodPut {
			middleware.AuthMiddleware(chatHandler.UpdateGroup).ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			middleware.AuthMiddleware(chatHandler.DeleteChat).ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/messages/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodDelete:
			middleware.AuthMiddleware(messageHandler.DeleteMessage).ServeHTTP(w, r)
		case http.MethodPut:
			middleware.AuthMiddleware(messageHandler.UpdateMessage).ServeHTTP(w, r)
		default:
			http.Error(w, "Method not allowed", 405)
		}
	})

	handler := middleware.CORSMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("Server starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}