package main

import (
    "encoding/json"
    "fmt"
    "log"
    "math/rand"
    "time"
)

type Transaction struct {
    Amount      float64 `json:"amount"`
    Category    string  `json:"category"`
    Description string  `json:"description"`
    Date        string  `json:"date"`
}

func main() {
    rand.Seed(time.Now().UnixNano())
    
    categories := []string{"food", "transport", "entertainment", "utilities", "shopping"}
    descriptions := []string{
        "Grocery shopping", "Bus ticket", "Movie night", 
        "Electricity bill", "Clothes", "Restaurant", 
        "Taxi", "Netflix subscription", "Water bill",
        "Book purchase", "Coffee", "Lunch", "Gas", 
        "Concert tickets", "Phone bill",
    }
    
    var transactions []Transaction
    
    // Генерируем 50 транзакций
    for i := 1; i <= 50; i++ {
        category := categories[rand.Intn(len(categories))]
        
        transaction := Transaction{
            Amount:      float64(rand.Intn(5000)+100) / 100.0, // 1.00 - 50.00
            Category:    category,
            Description: descriptions[rand.Intn(len(descriptions))],
            Date:        fmt.Sprintf("2024-01-%02d", rand.Intn(31)+1),
        }
        
        // 10% chance of invalid transaction (negative amount)
        if rand.Intn(10) == 0 {
            transaction.Amount = -10.0
        }
        
        transactions = append(transactions, transaction)
    }
    
    data, err := json.MarshalIndent(transactions, "", "  ")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(string(data))
}
