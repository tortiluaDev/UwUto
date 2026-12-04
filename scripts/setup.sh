#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ ! -f .env ]; then
  umask 077
  cp .env.example .env
  minio_secret=$(openssl rand -hex 24)
  admin_secret=$(openssl rand -hex 18)
  sed -i.bak "s/replace-with-random-secret/$minio_secret/; s/replace-with-random-password/$admin_secret/" .env
  rm -f .env.bak
  echo 'Создан .env со случайными локальными паролями. Пароль администратора указан в ADMIN_PASSWORD.'
fi
(cd backend && go mod download)
(cd frontend && npm ci --cache ../work/npm-cache --no-audit --no-fund)
echo 'Зависимости установлены. Запуск: make storage, make demo, make frontend (два терминала).'
