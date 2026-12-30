
package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/joho/godotenv"
    "github.com/shopivo/cart-service/src/client"
    "github.com/shopivo/cart-service/src/config"
    "github.com/shopivo/cart-service/src/handler"
    "github.com/shopivo/cart-service/src/middleware"
    "github.com/shopivo/cart-service/src/repository"
    "github.com/shopivo/cart-service/src/service"

    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
    // Load local .env if available.
    // Docker Compose provides environment variables directly.
    if err := godotenv.Load(); err != nil {
        log.Println("Using environment variables from runtime")
    }

    cfg := config.Load()

    // MongoDB connection
    ctx, cancel := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )

    mongoClient, err := mongo.Connect(
        options.Client().ApplyURI(cfg.MongoURI),
    )
    if err != nil {
        cancel()
        log.Fatal("MongoDB connection failed: ", err)
    }

    if err := mongoClient.Ping(ctx, nil); err != nil {
        cancel()
        log.Fatal("MongoDB ping failed: ", err)
    }

    cancel()

    defer func() {
        ctx, cancel := context.WithTimeout(
            context.Background(),
            10*time.Second,
        )
        defer cancel()

        if err := mongoClient.Disconnect(ctx); err != nil {
            log.Println("MongoDB disconnect error:", err)
        }
    }()

    collection := mongoClient.
        Database(cfg.MongoDatabase).
        Collection("carts")

    cartRepository := repository.NewCartRepository(collection)

    productClient := client.NewProductClient(
        cfg.ProductServiceURL,
    )

    userClient := client.NewUserClient(
        cfg.AuthServiceURL,
    )

    cartService := service.NewCartService(
        cartRepository,
        productClient,
        userClient,
    )

    cartHandler := handler.NewCartHandler(
        cartService,
        userClient,
    )

    mux := http.NewServeMux()

    mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")

        json.NewEncoder(w).Encode(map[string]string{
            "status":    "ok",
            "service":   "shopivo-cart-service",
            "message":   "Welcome to Shopivo Cart API",
            "database":  "MongoDB",
            "language":  "Go",
            "framework": "Standard Library",
        })
    })

    mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
        handlerHealth(w)
    })

    mux.HandleFunc("GET /cart", cartHandler.Get)
    mux.HandleFunc("POST /cart/items", cartHandler.AddItem)
    mux.HandleFunc("DELETE /cart/items/{productId}", cartHandler.RemoveItem)
    mux.HandleFunc("DELETE /cart/all", cartHandler.Clear)

    server := &http.Server{
        Addr:              ":" + cfg.Port,
        Handler:           middleware.Logging(mux),
        ReadHeaderTimeout: 5 * time.Second,
    }

    // Graceful shutdown
    go func() {
        log.Printf("Cart service listening on port %s", cfg.Port)

        if err := server.ListenAndServe(); err != nil &&
            err != http.ErrServerClosed {
            log.Fatal("HTTP server error: ", err)
        }
    }()

    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

    <-stop

    log.Println("Shutting down Cart service...")

    shutdownCtx, shutdownCancel := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )
    defer shutdownCancel()

    if err := server.Shutdown(shutdownCtx); err != nil {
        log.Println("HTTP shutdown error:", err)
    }
}

func handlerHealth(w http.ResponseWriter) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    _, _ = w.Write([]byte(
        `{"status":"ok","service":"shopivo-cart-service"}`,
    ))
}

// test1