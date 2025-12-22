#!/bin/bash

echo "1. Останавливаем старые контейнеры..."
docker compose down 2>/dev/null

echo "2. Запускаем проект..."
docker compose up --build -d

echo "3. Ждем запуска..."
sleep 10

echo "4. Проверяем работу..."
curl -s http://localhost:8080/register && echo "✅ Проект работает!" || echo "❌ Проект не запущен"

echo ""
echo "🚀 Ваш публичный URL: https://d801dd73aea347.lhr.life"
echo "📝 Используйте его в Google Apps Script"
