package main

import (
    "log"
    "net/http"
    "order-service/internal/cache"
    "order-service/internal/database"
    "order-service/internal/handler"
    "order-service/internal/nats"
)

func main() {
    // Замените пароль на свой!!
    db, err := database.New("host=localhost port=5432 user=postgres password=123456 dbname=order_service sslmode=disable")
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer db.Close()

    // Инициализация кэша и восстановление из БД
    cache := cache.New()
    orders, err := db.RestoreCache()
    if err != nil {
        log.Fatal("Failed to restore cache:", err)
    }
    
    for uid, order := range orders {
        cache.Set(order)
        log.Printf("Restored order %s to cache", uid)
    }

    // Подписка на NATS
    subscriber, err := nats.New("test-cluster", "order-service-client", cache, db)
    if err != nil {
        log.Fatal("Failed to connect to NATS:", err)
    }
    defer subscriber.Close()

    if err := subscriber.Subscribe("orders"); err != nil {
        log.Fatal("Failed to subscribe:", err)
    }

    // HTTP сервер
    handler := handler.New(cache)
    http.HandleFunc("/order", handler.GetOrder)
    http.HandleFunc("/", handler.GetIndex)

    log.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}