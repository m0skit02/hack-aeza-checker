#!/bin/bash
set -e

echo "🚀 Начинаю деплой проекта Posusekam..."

# Проверяем, установлен ли Docker
if ! command -v docker &> /dev/null
then
    echo "⚙️ Устанавливаю Docker..."
    apt update
    apt install -y docker.io docker-compose
    systemctl enable docker --now
else
    echo "✅ Docker уже установлен"
fi

# Переходим в директорию проекта
cd /root/hackaton-aeza-checker || { echo "❌ Проект не найден в /root/hackaton-aeza-checker"; exit 1; }

# Создаём .env если нет
if [ ! -f .env ]; then
cat <<EOF > .env
POSTGRES_USER=admin
POSTGRES_PASSWORD=supersecret
POSTGRES_DB=checker
NATS_URL=nats://nats:4222
EOF
echo "🧩 Файл .env создан"
fi

# Собираем и запускаем контейнеры
echo "🐳 Запускаю контейнеры..."
docker compose down -v --remove-orphans
docker compose up -d --build

echo "✅ Деплой завершён успешно!"
echo ""
echo "🌍 Проверяй сайт по адресу: http://$(hostname -I | awk '{print $1}')"
echo "📡 API: http://$(hostname -I | awk '{print $1}'):8080"