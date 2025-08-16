package main

import (
	"fmt"
	"log"
	"net/http"
	"simple-api/handlers"
	"simple-api/services"
)

func main() {
    productService := services.NewProductService()
    
    // Создаем обработчики
    productHandlers := handlers.NewProductHandlers(productService)
    
    // Настраиваем маршруты
    setupRoutes(productHandlers)
    
    // Информация о запуске
    port := ":8080"
    printServerInfo(port)
    
    // Запускаем сервер
    log.Fatal(http.ListenAndServe(port, nil))
}

func setupRoutes(productHandlers *handlers.ProductHandlers) {
    // Главная страница
    http.HandleFunc("/", indexHandler)
    
    // API маршруты
    http.HandleFunc("/api/products", productHandlers.GetProducts)
    http.HandleFunc("/api/products/", productHandlers.GetProductByID)
    http.HandleFunc("/api/categories", productHandlers.GetCategories)
    
    // Статические файлы
    http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))
}

// indexHandler обрабатывает главную страницу
func indexHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    http.ServeFile(w, r, "static/index.html")
}

func printServerInfo(port string) {
    fmt.Printf("🚀 Сервер запущен на http://localhost%s\n", port)
    fmt.Println("📋 Доступные эндпоинты:")
    fmt.Println("   GET  /                           - Главная страница")
    fmt.Println("   GET  /api/products               - Все товары")
    fmt.Println("   GET  /api/products?category=electronics - Фильтр по категории")
    fmt.Println("   GET  /api/products?min_price=1000 - Фильтр по минимальной цене")
    fmt.Println("   GET  /api/products?max_price=5000 - Фильтр по максимальной цене")
    fmt.Println("   GET  /api/products?in_stock=true  - Только товары в наличии")
    fmt.Println("   GET  /api/products?search=phone   - Поиск по названию/описанию")
    fmt.Println("   GET  /api/products/1             - Товар с ID=1")
    fmt.Println("   GET  /api/categories             - Список категорий")
    fmt.Println("   POST /api/products               - Создать товар (JSON)")
}
