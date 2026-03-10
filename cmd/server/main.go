// package main

// import (
// 	"github.com/gin-gonic/gin"
// 	"github.com/username/stretus-auth-service/internal/adapters/http/handler" // Make sure this is imported
// 	"github.com/username/stretus-auth-service/internal/adapters/http/middleware"
// 	"github.com/username/stretus-auth-service/internal/adapters/keycloak"
// 	"github.com/username/stretus-auth-service/internal/application"
// )

// func main() {
// 	// 1. Setup Infrastructure (Adapters)
// 	// Use the values from your Keycloak setup
// 	kcAdapter := keycloak.NewKeycloakAdapter(
// 		"http://localhost:8080",
// 		"stretus-auth-client",
// 		"9qLuzfUC9tNclSfo32yDQsCOd9SGEXxP",
// 		"stretus-realm",
// 	)

// 	// 2. Setup Application Logic
// 	authService := application.NewAuthService(kcAdapter)

// 	// 3. Setup Handlers
// 	authHandler := &handler.AuthHandler{Service: authService}

// 	// 4. Setup Router
// 	r := gin.Default()

// 	// --- ROUTES ---

// 	// Public Route
// 	r.POST("/login", authHandler.Login)
// 	r.POST("/register", authHandler.Register)
// 	r.POST("/auth/assign-role", authHandler.AssignRole)
// 	r.GET("/login", authHandler.GoogleLogin)

// 	r.GET("/callback", authHandler.GoogleCallback)
// 	// 'User' is default in Keycloak

// 	// userRoutes := r.Group("/api/user")
// 	// userRoutes.Use(middleware.AuthMiddleware(authService, "User"))
// 	// {
// 	// 	userRoutes.GET("/dashboard", func(c *gin.Context) {
// 	// 		c.JSON(200, gin.H{"message": "Welcome to your personal profile"})
// 	// 	})
// 	// }

// 	// Protected Route Group
// 	// s

// 	// adminRoutes := r.Group("/api/admin")
// 	// adminRoutes.Use(middleware.AuthMiddleware(authService, "Admin"))
// 	// {
// 	// 	adminRoutes.GET("/dashboard", func(c *gin.Context) {
// 	// 		c.JSON(200, gin.H{"message": "Welcome Admin!"})
// 	// 	})
// 	// }

// 	// streamRoutes := r.Group("/api/stream")
// 	// streamRoutes.Use(middleware.AuthMiddleware(authService, "Stream"))
// 	// {
// 	// 	streamRoutes.GET("/dashboard", func(c *gin.Context) {
// 	// 		c.JSON(200, gin.H{"message": "Welcome Stream!"})
// 	// 	})
// 	// }

// 	// Start Server

// 	strategyRoutes := r.Group("/api/strategy")
// 	strategyRoutes.Use(middleware.PermissionMiddleware(
// 		authService, "strategy:view"))
// 	{
// 		strategyRoutes.GET("/list", func(c *gin.Context) {
// 			c.JSON(200, gin.H{"message": "Strategy list"})
// 		})
// 	}

// 	r.POST("/api/strategy/create",
// 		middleware.PermissionMiddleware(
// 			authService, "strategy:create"),
// 		func(c *gin.Context) {
// 			c.JSON(200, gin.H{"message": "Strategy created"})
// 		})

// 	r.POST("/api/strategy/backtest",
// 		middleware.PermissionMiddleware(
// 			authService, "strategy:backtest"),
// 		func(c *gin.Context) {
// 			c.JSON(200, gin.H{"message": "Backtest started"})
// 		})

// 	r.POST("/api/strategy/deploy",
// 		middleware.PermissionMiddleware(
// 			authService, "strategy:deploy"),
// 		func(c *gin.Context) {
// 			c.JSON(200, gin.H{"message": "Strategy deployed"})
// 		})

// 	// Broker Routes
// 	r.GET("/api/broker/dashboard",
// 		middleware.PermissionMiddleware(
// 			authService, "broker:dashboard"),
// 		func(c *gin.Context) {
// 			c.JSON(200, gin.H{"message": "Broker Dashboard"})
// 		})

// 	r.GET("/api/broker/risk",
// 		middleware.PermissionMiddleware(
// 			authService, "risk:view"),
// 		func(c *gin.Context) {
// 			c.JSON(200, gin.H{"message": "Risk & Exposure"})
// 		})

// 	r.GET("/api/broker/orders",
// 		middleware.PermissionMiddleware(
// 			authService, "order:monitor"),
// 		func(c *gin.Context) {
// 			c.JSON(200, gin.H{"message": "Order Monitor"})
// 		})

//		r.GET("/api/broker/clients",
//			middleware.PermissionMiddleware(
//				authService, "client:view"),
//			func(c *gin.Context) {
//				c.JSON(200, gin.H{"message": "Client List"})
//			})
//		r.POST("/auth/refresh", authHandler.RefreshToken)
//		r.POST("/auth/logout", authHandler.Logout)
//		r.Run(":8000")
//	}
package main

import (
	"log"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	grpcserver "github.com/username/stretus-auth-service/internal/adapters/grpc/server"
	"github.com/username/stretus-auth-service/internal/adapters/http/handler"
	"github.com/username/stretus-auth-service/internal/adapters/http/middleware"
	"github.com/username/stretus-auth-service/internal/adapters/keycloak"
	"github.com/username/stretus-auth-service/internal/application"
	pb "github.com/username/stretus-auth-service/proto"
)

func main() {
	// Setup — Same Rahega ✅
	err := godotenv.Load()

	kcAdapter := keycloak.NewKeycloakAdapter(
		os.Getenv("KEYCLOAK_URL"),
		os.Getenv("KEYCLOAK_CLIENT_ID"),
		os.Getenv("KEYCLOAK_CLIENT_SECRET"),
		os.Getenv("KEYCLOAK_REALM"),
	)
	authService := application.NewAuthService(kcAdapter)
	authHandler := &handler.AuthHandler{Service: authService}

	// HTTP Server — Goroutine mein ✅
	go func() {
		r := gin.Default()

		// Same Routes Jo Pehle The ✅
		r.POST("/login", authHandler.Login)
		r.POST("/register", authHandler.Register)
		r.POST("/auth/assign-role", authHandler.AssignRole)
		r.POST("/auth/refresh", authHandler.RefreshToken)
		r.POST("/auth/logout", authHandler.Logout)
		r.GET("/login", authHandler.GoogleLogin)
		r.GET("/callback", authHandler.GoogleCallback)

		// Strategy Routes — Same ✅
		strategyRoutes := r.Group("/api/strategy")
		strategyRoutes.Use(middleware.PermissionMiddleware(
			authService, "strategy:view"))
		{
			strategyRoutes.GET("/list", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Strategy list"})
			})
		}

		r.POST("/api/strategy/create",
			middleware.PermissionMiddleware(authService, "strategy:create"),
			func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Strategy created"})
			})

		r.POST("/api/strategy/backtest",
			middleware.PermissionMiddleware(authService, "strategy:backtest"),
			func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Backtest started"})
			})

		r.POST("/api/strategy/deploy",
			middleware.PermissionMiddleware(authService, "strategy:deploy"),
			func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Strategy deployed"})
			})

		// Broker Routes — Same ✅
		r.GET("/api/broker/dashboard",
			middleware.PermissionMiddleware(authService, "broker:dashboard"),
			func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Broker Dashboard"})
			})

		r.GET("/api/broker/risk",
			middleware.PermissionMiddleware(authService, "risk:view"),
			func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Risk & Exposure"})
			})

		r.GET("/api/broker/orders",
			middleware.PermissionMiddleware(authService, "order:monitor"),
			func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Order Monitor"})
			})

		r.GET("/api/broker/clients",
			middleware.PermissionMiddleware(authService, "client:view"),
			func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Client List"})
			})
		httpPort := os.Getenv("HTTP_PORT")
		log.Println("✅ HTTP Server :" + httpPort)

		r.Run(":" + httpPort)

	}()
	grpcPort := os.Getenv("GRPC_PORT")
	lis, err := net.Listen("tcp", ":"+grpcPort)

	// gRPC Server — Naya ✅
	if err != nil {
		log.Fatalf("❌ Failed: %v", err)
	}

	grpcSrv := grpc.NewServer()

	pb.RegisterAuthServiceServer(
		grpcSrv,
		grpcserver.NewAuthGRPCServer(authService))

	reflection.Register(grpcSrv)

	log.Println("✅ gRPC Server :" + grpcPort)

	grpcSrv.Serve(lis)
}
