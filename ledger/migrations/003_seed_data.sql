-- Тестовые данные для CashCraft

-- Вставка тестовых бюджетов (если еще не существуют)
INSERT INTO budgets (category, limit_amount) VALUES
('food', 5000.00),
('transport', 3000.00),
('entertainment', 2000.00),
('utilities', 1500.00),
('shopping', 2500.00)
ON CONFLICT (category) DO NOTHING;

-- Вставка тестовых транзакций
INSERT INTO transactions (amount, category, description, date) VALUES
(1250.75, 'food', 'Grocery shopping for the month', '2024-01-15'),
(450.50, 'transport', 'Monthly bus pass', '2024-01-16'),
(320.25, 'entertainment', 'Movie night with friends', '2024-01-17'),
(180.00, 'utilities', 'Electricity bill', '2024-01-18'),
(750.30, 'shopping', 'New clothes', '2024-01-19'),
(200.00, 'food', 'Restaurant dinner', '2024-01-20'),
(150.00, 'transport', 'Taxi to airport', '2024-01-21'),
(450.00, 'entertainment', 'Concert tickets', '2024-01-22'),
(120.50, 'utilities', 'Water bill', '2024-01-23'),
(300.75, 'shopping', 'Electronics', '2024-01-24')
ON CONFLICT DO NOTHING;
