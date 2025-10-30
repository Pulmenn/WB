package handler

import (
    "encoding/json"
    "html/template"
    "net/http"
    "order-service/internal/cache"
)

type Handler struct {
    cache *cache.Cache
}

func New(cache *cache.Cache) *Handler {
    return &Handler{
        cache: cache,
    }
}

func (h *Handler) GetIndex(w http.ResponseWriter, r *http.Request) {
    // Главная страница только с поиском
    tmpl := template.Must(template.ParseFiles("templates/index.html"))
    tmpl.Execute(w, nil)
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
    uid := r.URL.Query().Get("id")
    if uid == "" {
        // Если ID не указан, показываем главную страницу
        h.GetIndex(w, r)
        return
    }

    order, exists := h.cache.Get(uid)
    if !exists {
        // Если заказ не найден, показываем главную с сообщением об ошибке
        data := struct {
            Error string
        }{
            Error: "Заказ с ID '" + uid + "' не найден",
        }
        tmpl := template.Must(template.ParseFiles("templates/index.html"))
        tmpl.Execute(w, data)
        return
    }

    // Определяем формат ответа
    format := r.URL.Query().Get("format")
    if format == "json" {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(order)
        return
    }

    // HTML ответ с деталями заказа
    tmpl := template.Must(template.ParseFiles("templates/order.html"))
    tmpl.Execute(w, order)
}