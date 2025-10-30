package database

import (
    "database/sql"
    "order-service/internal/model"
    
    _ "github.com/lib/pq"
)

type DB struct {
    *sql.DB
}

func New(connStr string) (*DB, error) {
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, err
    }
    
    if err = db.Ping(); err != nil {
        return nil, err
    }
    
    return &DB{db}, nil
}

func (db *DB) SaveOrder(order *model.Order) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Вставка в orders
    _, err = tx.Exec(`
        INSERT INTO orders (order_uid, track_number, entry, locale, internal_signature, 
                          customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
        ON CONFLICT (order_uid) DO NOTHING`,
        order.OrderUID, order.TrackNumber, order.Entry, order.Locale, order.InternalSignature,
        order.CustomerID, order.DeliveryService, order.Shardkey, order.SmID, order.DateCreated, order.OofShard)
    if err != nil {
        return err
    }

    // Вставка в deliveries
    _, err = tx.Exec(`
        INSERT INTO deliveries (order_uid, name, phone, zip, city, address, region, email)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        ON CONFLICT (order_uid) DO NOTHING`,
        order.OrderUID, order.Delivery.Name, order.Delivery.Phone, order.Delivery.Zip,
        order.Delivery.City, order.Delivery.Address, order.Delivery.Region, order.Delivery.Email)
    if err != nil {
        return err
    }

    // Вставка в payments
    _, err = tx.Exec(`
        INSERT INTO payments (order_uid, transaction, request_id, currency, provider, 
                            amount, payment_dt, bank, delivery_cost, goods_total, custom_fee)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
        ON CONFLICT (order_uid) DO NOTHING`,
        order.OrderUID, order.Payment.Transaction, order.Payment.RequestID, order.Payment.Currency,
        order.Payment.Provider, order.Payment.Amount, order.Payment.PaymentDt, order.Payment.Bank,
        order.Payment.DeliveryCost, order.Payment.GoodsTotal, order.Payment.CustomFee)
    if err != nil {
        return err
    }

    // Вставка в items
    for _, item := range order.Items {
        _, err = tx.Exec(`
            INSERT INTO items (order_uid, chrt_id, track_number, price, rid, name, 
                             sale, size, total_price, nm_id, brand, status)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
            order.OrderUID, item.ChrtID, item.TrackNumber, item.Price, item.Rid, item.Name,
            item.Sale, item.Size, item.TotalPrice, item.NmID, item.Brand, item.Status)
        if err != nil {
            return err
        }
    }

    return tx.Commit()
}

func (db *DB) RestoreCache() (map[string]*model.Order, error) {
    orders := make(map[string]*model.Order)
    
    rows, err := db.Query(`
        SELECT o.order_uid, o.track_number, o.entry, o.locale, o.internal_signature,
               o.customer_id, o.delivery_service, o.shardkey, o.sm_id, o.date_created, o.oof_shard,
               d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
               p.transaction, p.request_id, p.currency, p.provider, p.amount, p.payment_dt,
               p.bank, p.delivery_cost, p.goods_total, p.custom_fee
        FROM orders o
        LEFT JOIN deliveries d ON o.order_uid = d.order_uid
        LEFT JOIN payments p ON o.order_uid = p.order_uid`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var order model.Order
        err := rows.Scan(
            &order.OrderUID, &order.TrackNumber, &order.Entry, &order.Locale, &order.InternalSignature,
            &order.CustomerID, &order.DeliveryService, &order.Shardkey, &order.SmID, &order.DateCreated, &order.OofShard,
            &order.Delivery.Name, &order.Delivery.Phone, &order.Delivery.Zip, &order.Delivery.City,
            &order.Delivery.Address, &order.Delivery.Region, &order.Delivery.Email,
            &order.Payment.Transaction, &order.Payment.RequestID, &order.Payment.Currency, &order.Payment.Provider,
            &order.Payment.Amount, &order.Payment.PaymentDt, &order.Payment.Bank, &order.Payment.DeliveryCost,
            &order.Payment.GoodsTotal, &order.Payment.CustomFee,
        )
        if err != nil {
            return nil, err
        }

        // Загружаем items
        items, err := db.getItems(order.OrderUID)
        if err != nil {
            return nil, err
        }
        order.Items = items

        orders[order.OrderUID] = &order
    }

    return orders, nil
}

func (db *DB) getItems(orderUID string) ([]model.Item, error) {
    var items []model.Item
    
    rows, err := db.Query(`
        SELECT chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status
        FROM items WHERE order_uid = $1`, orderUID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var item model.Item
        err := rows.Scan(&item.ChrtID, &item.TrackNumber, &item.Price, &item.Rid, &item.Name,
            &item.Sale, &item.Size, &item.TotalPrice, &item.NmID, &item.Brand, &item.Status)
        if err != nil {
            return nil, err
        }
        items = append(items, item)
    }

    return items, nil
}

func (db *DB) Close() error {
    return db.DB.Close()
}