package services

import (
	"simple-api/models"
	"strconv"
	"strings"
)

type ProductService struct {
    products []models.Product
}

func NewProductService() *ProductService {
    return &ProductService{
        products: getInitialProducts(),
    }
}

func (ps *ProductService) GetProducts(params models.FilterParams) []models.Product {
    return ps.filterProducts(ps.products, params)
}

func (ps *ProductService) GetProductByID(id int) (*models.Product, bool) {
    for _, product := range ps.products {
        if product.ID == id {
            return &product, true
        }
    }
    return nil, false
}

func (ps *ProductService) AddProduct(product models.Product) models.Product {
    maxID := 0
    for _, p := range ps.products {
        if p.ID > maxID {
            maxID = p.ID
        }
    }
    product.ID = maxID + 1
    
    ps.products = append(ps.products, product)
    return product
}

func (ps *ProductService) UpdateProduct(id int, updatedProduct models.Product) (*models.Product, bool) {
    for i, product := range ps.products {
        if product.ID == id {
            updatedProduct.ID = id
            ps.products[i] = updatedProduct
            return &updatedProduct, true
        }
    }
    return nil, false
}

func (ps *ProductService) DeleteProduct(id int) bool {
    for i, product := range ps.products {
        if product.ID == id {
            ps.products = append(ps.products[:i], ps.products[i+1:]...)
            return true
        }
    }
    return false
}

func (ps *ProductService) GetCategories() []string {
    categoryMap := make(map[string]bool)
    
    for _, product := range ps.products {
        categoryMap[product.Category] = true
    }
    
    categories := make([]string, 0, len(categoryMap))
    for category := range categoryMap {
        categories = append(categories, category)
    }
    
    return categories
}

func (ps *ProductService) SearchProducts(query string, params models.FilterParams) []models.Product {
    if query == "" {
        return ps.filterProducts(ps.products, params)
    }
    
    query = strings.ToLower(query)
    var matchedProducts []models.Product
    
    for _, product := range ps.products {
        if strings.Contains(strings.ToLower(product.Name), query) ||
           strings.Contains(strings.ToLower(product.Description), query) {
            matchedProducts = append(matchedProducts, product)
        }
    }
    
    return ps.filterProducts(matchedProducts, params)
}

func (ps *ProductService) filterProducts(products []models.Product, params models.FilterParams) []models.Product {
    var filtered []models.Product
    
    for _, product := range products {
        if !ps.matchesFilter(product, params) {
            continue
        }
        filtered = append(filtered, product)
    }
    
    return filtered
}

func (ps *ProductService) matchesFilter(product models.Product, params models.FilterParams) bool {
    if params.Category != "" && !strings.EqualFold(product.Category, params.Category) {
        return false
    }
    
    if params.MinPrice != nil && product.Price < *params.MinPrice {
        return false
    }
    
    if params.MaxPrice != nil && product.Price > *params.MaxPrice {
        return false
    }
    
    if params.InStock != nil {
        if *params.InStock && product.Stock <= 0 {
            return false
        }
        if !*params.InStock && product.Stock > 0 {
            return false
        }
    }
    
    return true
}

func ParseFilterParams(category, minPriceStr, maxPriceStr, inStockStr string) models.FilterParams {
    params := models.FilterParams{
        Category: category,
    }
    
    if minPriceStr != "" {
        if minPrice, err := strconv.ParseFloat(minPriceStr, 64); err == nil {
            params.MinPrice = &minPrice
        }
    }
    
    if maxPriceStr != "" {
        if maxPrice, err := strconv.ParseFloat(maxPriceStr, 64); err == nil {
            params.MaxPrice = &maxPrice
        }
    }
    
    if inStockStr != "" {
        if inStock, err := strconv.ParseBool(inStockStr); err == nil {
            params.InStock = &inStock
        }
    }
    
    return params
}

func getInitialProducts() []models.Product {
    return []models.Product{
        {1, "iPhone 15", "Новейший смартфон от Apple с передовыми технологиями", 89990, "electronics", 15},
        {2, "Samsung Galaxy S23", "Флагманский Android смартфон с отличной камерой", 79990, "electronics", 12},
        {3, "MacBook Pro", "Ноутбук для профессионалов с процессором M2", 199990, "electronics", 8},
        {4, "AirPods Pro", "Беспроводные наушники с активным шумоподавлением", 24990, "electronics", 25},
        {5, "iPad Air", "Планшет для работы и развлечений", 64990, "electronics", 18},
        
        {6, "Мужская рубашка", "Классическая белая рубашка из хлопка", 3500, "clothing", 30},
        {7, "Женское платье", "Элегантное вечернее платье", 8900, "clothing", 18},
        {8, "Джинсы Levi's", "Классические джинсы прямого кроя", 6500, "clothing", 22},
        {9, "Кроссовки Nike", "Спортивные кроссовки для бега", 12500, "clothing", 35},
        {10, "Зимняя куртка", "Теплая зимняя куртка с мембраной", 15900, "clothing", 14},
        
        {11, "Гарри Поттер", "Полное собрание книг о юном волшебнике", 2500, "books", 50},
        {12, "Изучаем Go", "Практическое руководство по программированию на Go", 1800, "books", 40},
        {13, "Алгоритмы", "Фундаментальные алгоритмы и структуры данных", 3200, "books", 28},
        {14, "Чистый код", "Создание, анализ и рефакторинг кода", 2100, "books", 33},
        {15, "JavaScript. Подробное руководство", "Полное руководство по JavaScript", 2800, "books", 0}, // Нет в наличии
    }
}
