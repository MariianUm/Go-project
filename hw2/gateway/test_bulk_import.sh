#!/bin/bash

echo "=== Тестирование bulk импорта транзакций ==="
echo

# Тест 1: Нормальный запрос с 5 воркерами
echo "Тест 1: Отправка 10 транзакций с 5 воркерами"
curl -X POST http://localhost:8081/api/transactions/bulk?workers=5 \
  -H "Content-Type: application/json" \
  -d '[
    {"amount": 100.50, "category": "food", "description": "Groceries", "date": "2024-01-15"},
    {"amount": 50.00, "category": "transport", "description": "Bus ticket", "date": "2024-01-16"},
    {"amount": 200.00, "category": "entertainment", "description": "Cinema", "date": "2024-01-17"},
    {"amount": 75.30, "category": "food", "description": "Restaurant", "date": "2024-01-18"},
    {"amount": 120.00, "category": "transport", "description": "Taxi", "date": "2024-01-19"},
    {"amount": 300.00, "category": "shopping", "description": "Clothes", "date": "2024-01-20"},
    {"amount": 45.50, "category": "utilities", "description": "Electricity", "date": "2024-01-21"},
    {"amount": 80.00, "category": "entertainment", "description": "Concert", "date": "2024-01-22"},
    {"amount": -10.00, "category": "food", "description": "Invalid amount", "date": "2024-01-23"},
    {"amount": 150.00, "category": "", "description": "Missing category", "date": "2024-01-24"}
  ]' | jq .
echo

# Тест 2: Большой объем данных
echo "Тест 2: Отправка 20 транзакций (используем сгенерированный файл)"
if [ -f "test_transactions.json" ]; then
  curl -X POST http://localhost:8081/api/transactions/bulk?workers=10 \
    -H "Content-Type: application/json" \
    --data-binary @test_transactions.json | jq .
else
  echo "Файл test_transactions.json не найден"
fi
echo

# Тест 3: Маленький таймаут (должен вернуть timeout)
echo "Тест 3: Запрос с маленьким таймаутом"
export REQUEST_TIMEOUT="100ms"
# Нужно перезапустить gateway с этим таймаутом
echo "Перезапустите gateway с REQUEST_TIMEOUT=100ms"
echo

# Тест 4: Параметр workers
echo "Тест 4: Разное количество воркеров"
for workers in 1 2 5 10; do
  echo "Воркеров: $workers"
  curl -s -X POST "http://localhost:8081/api/transactions/bulk?workers=$workers" \
    -H "Content-Type: application/json" \
    -d '[{"amount": 100, "category": "test", "description": "test", "date": "2024-01-01"}]' | jq -r '"  Принято: \(.accepted), Отклонено: \(.rejected)"'
done
