package cache

import (
    "sync"
    "order-service/internal/model"
)

type Cache struct {
    sync.RWMutex
    orders map[string]*model.Order
}

func New() *Cache {
    return &Cache{
        orders: make(map[string]*model.Order),
    }
}

func (c *Cache) Set(order *model.Order) {
    c.Lock()
    defer c.Unlock()
    c.orders[order.OrderUID] = order
}

func (c *Cache) Get(uid string) (*model.Order, bool) {
    c.RLock()
    defer c.RUnlock()
    order, exists := c.orders[uid]
    return order, exists
}

func (c *Cache) GetAll() map[string]*model.Order {
    c.RLock()
    defer c.RUnlock()
    return c.orders
}