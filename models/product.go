package models

type Product struct {
    ID          int     `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    Category    string  `json:"category"`
    Stock       int     `json:"stock"`
}

type FilterParams struct {
    Category string
    MinPrice *float64
    MaxPrice *float64
    InStock  *bool    
}

type ProductResponse struct {
    Products []Product `json:"products"`
    Total    int       `json:"total"`
    Page     int       `json:"page"`
    PerPage  int       `json:"per_page"`
}
