package nats

import (
    "encoding/json"
    "log"
    "order-service/internal/cache"
    "order-service/internal/database"
    "order-service/internal/model"

    "github.com/nats-io/stan.go"
)

type Subscriber struct {
    sc      stan.Conn
    cache   *cache.Cache
    db      *database.DB
}

func New(clusterID, clientID string, cache *cache.Cache, db *database.DB) (*Subscriber, error) {
    sc, err := stan.Connect(clusterID, clientID, stan.NatsURL("nats://localhost:4222"))
    if err != nil {
        return nil, err
    }

    log.Println("Successfully connected to NATS")

    return &Subscriber{
        sc:    sc,
        cache: cache,
        db:    db,
    }, nil
}

func (s *Subscriber) Subscribe(channel string) error {
    log.Printf("Attempting to subscribe to channel: %s", channel)
    
    _, err := s.sc.Subscribe(channel, func(msg *stan.Msg) {
        log.Printf("Received message: %s", string(msg.Data))
        
        var order model.Order
        if err := json.Unmarshal(msg.Data, &order); err != nil {
            log.Printf("Error unmarshaling message: %v", err)
            return
        }

        log.Printf("Processing order: %s", order.OrderUID)

        // Валидация данных
        if order.OrderUID == "" {
            log.Printf("Invalid order: missing order_uid")
            return
        }
        if order.TrackNumber == "" {
            log.Printf("Invalid order: missing track_number")
            return
        }
        if len(order.Items) == 0 {
            log.Printf("Invalid order: no items")
            return
        }
        if order.Payment.Transaction == "" {
            log.Printf("Invalid order: missing payment transaction")
            return
        }

        // Сохраняем в БД
        if err := s.db.SaveOrder(&order); err != nil {
            log.Printf("Error saving order to DB: %v", err)
            return
        }

        // Сохраняем в кэш
        s.cache.Set(&order)
        log.Printf("Order %s processed successfully", order.OrderUID)
    }, stan.DurableName("order-service"))

    if err != nil {
        return err
    }

    log.Printf("Successfully subscribed to channel: %s", channel)
    return nil
}

func (s *Subscriber) Close() {
    s.sc.Close()
}