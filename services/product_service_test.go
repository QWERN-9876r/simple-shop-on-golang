package services

import (
	"simple-api/models"
	"testing"
)

func TestFilterProducts(t *testing.T) {
    service := NewProductService()
    
    t.Run("Filter by category", func(t *testing.T) {
        params := models.FilterParams{Category: "electronics"}
        products := service.GetProducts(params)
        
        for _, product := range products {
            if product.Category != "electronics" {
                t.Errorf("Expected category 'electronics', got '%s'", product.Category)
            }
        }
    })
    
    t.Run("Filter by price range", func(t *testing.T) {
        minPrice := 5000.0
        maxPrice := 50000.0
        params := models.FilterParams{
            MinPrice: &minPrice,
            MaxPrice: &maxPrice,
        }
        products := service.GetProducts(params)
        
        for _, product := range products {
            if product.Price < minPrice || product.Price > maxPrice {
                t.Errorf("Product price %.2f is outside range [%.2f, %.2f]", 
                    product.Price, minPrice, maxPrice)
            }
        }
    })
    
    t.Run("Filter by stock", func(t *testing.T) {
        inStock := true
        params := models.FilterParams{InStock: &inStock}
        products := service.GetProducts(params)
        
        for _, product := range products {
            if product.Stock <= 0 {
                t.Errorf("Expected product in stock, got stock: %d", product.Stock)
            }
        }
    })
}

func TestSearchProducts(t *testing.T) {
    service := NewProductService()
    
    products := service.SearchProducts("iPhone", models.FilterParams{})
    
    if len(products) == 0 {
        t.Error("Expected to find iPhone products")
    }
    
    for _, product := range products {
        if !contains(product.Name, "iPhone") && !contains(product.Description, "iPhone") {
            t.Errorf("Product doesn't contain 'iPhone': %s", product.Name)
        }
    }
}

func contains(text, substr string) bool {
    return len(text) >= len(substr) && 
           (text == substr || 
            text[:len(substr)] == substr || 
            text[len(text)-len(substr):] == substr ||
            findInString(text, substr))
}

func findInString(text, substr string) bool {
    for i := 0; i <= len(text)-len(substr); i++ {
        if text[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}
