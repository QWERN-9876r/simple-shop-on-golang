package handlers

import (
	"encoding/json"
	"net/http"
	"simple-api/models"
	"simple-api/services"
	"sort"
	"strconv"
	"strings"
)

type ProductHandlers struct {
    productService *services.ProductService
}

func NewProductHandlers(productService *services.ProductService) *ProductHandlers {
    return &ProductHandlers{
        productService: productService,
    }
}

func (h *ProductHandlers) GetProductByID(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.Header().Set("Access-Control-Allow-Origin", "*")
    
    // Извлекаем ID из URL
    pathParts := strings.Split(r.URL.Path, "/")
    if len(pathParts) < 4 {
        h.sendError(w, http.StatusBadRequest, "Неверный формат URL")
        return
    }
    
    idStr := pathParts[3] // /api/products/{id}
    id, err := strconv.Atoi(idStr)
    if err != nil {
        h.sendError(w, http.StatusBadRequest, "Неверный ID товара")
        return
    }
    
    // Ищем товар
    product, found := h.productService.GetProductByID(id)
    if !found {
        h.sendError(w, http.StatusNotFound, "Товар не найден")
        return
    }
    
    json.NewEncoder(w).Encode(product)
}

func (h *ProductHandlers) CreateProduct(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.Header().Set("Access-Control-Allow-Origin", "*")
    
    if r.Method != http.MethodPost {
        h.sendError(w, http.StatusMethodNotAllowed, "Метод не разрешен")
        return
    }
    
    var newProduct models.Product
    if err := json.NewDecoder(r.Body).Decode(&newProduct); err != nil {
        h.sendError(w, http.StatusBadRequest, "Неверный формат JSON")
        return
    }
    
    if err := h.validateProduct(newProduct); err != nil {
        h.sendError(w, http.StatusBadRequest, err.Error())
        return
    }
    
    createdProduct := h.productService.AddProduct(newProduct)
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(createdProduct)
}

func (h *ProductHandlers) GetCategories(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.Header().Set("Access-Control-Allow-Origin", "*")
    
    categories := h.productService.GetCategories()
    json.NewEncoder(w).Encode(map[string][]string{
        "categories": categories,
    })
}

func (h *ProductHandlers) validateProduct(product models.Product) error {
    if product.Name == "" {
        return &ValidationError{"Название товара обязательно"}
    }
    if product.Price <= 0 {
        return &ValidationError{"Цена должна быть больше 0"}
    }
    if product.Category == "" {
        return &ValidationError{"Категория обязательна"}
    }
    if product.Stock < 0 {
        return &ValidationError{"Количество не может быть отрицательным"}
    }
    return nil
}

func (h *ProductHandlers) sendError(w http.ResponseWriter, statusCode int, message string) {
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(map[string]string{
        "error": message,
    })
}

type ValidationError struct {
    Message string
}

func (e *ValidationError) Error() string {
    return e.Message
}

func (h *ProductHandlers) GetProducts(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.Header().Set("Access-Control-Allow-Origin", "*")
    
    if r.Method != http.MethodGet {
        h.sendError(w, http.StatusMethodNotAllowed, "Метод не разрешен")
        return
    }
    
    category := r.URL.Query().Get("category")
    minPriceStr := r.URL.Query().Get("min_price")
    maxPriceStr := r.URL.Query().Get("max_price")
    inStockStr := r.URL.Query().Get("in_stock")
    searchQuery := r.URL.Query().Get("search")
    sortBy := r.URL.Query().Get("sort")
    
    filterParams := services.ParseFilterParams(category, minPriceStr, maxPriceStr, inStockStr)
    
    var products []models.Product
    if searchQuery != "" {
        products = h.productService.SearchProducts(searchQuery, filterParams)
    } else {
        products = h.productService.GetProducts(filterParams)
    }
    
    if sortBy != "" {
        products = h.sortProducts(products, sortBy)
    }
    
    if err := json.NewEncoder(w).Encode(products); err != nil {
        h.sendError(w, http.StatusInternalServerError, "Ошибка сериализации данных")
    }
}

func (h *ProductHandlers) sortProducts(products []models.Product, sortBy string) []models.Product {
    sorted := make([]models.Product, len(products))
    copy(sorted, products)
    
    switch sortBy {
    case "price_asc":
        sort.Slice(sorted, func(i, j int) bool {
            return sorted[i].Price < sorted[j].Price
        })
    case "price_desc":
        sort.Slice(sorted, func(i, j int) bool {
            return sorted[i].Price > sorted[j].Price
        })
    case "name":
        sort.Slice(sorted, func(i, j int) bool {
            return sorted[i].Name < sorted[j].Name
        })
    case "stock":
        sort.Slice(sorted, func(i, j int) bool {
            return sorted[i].Stock > sorted[j].Stock
        })
    }
    
    return sorted
}
