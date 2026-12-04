# Размещение UwUto: Vercel + VPS
Текущий проект целиком в Vercel Functions без переработки не запускается: ему нужны постоянная SQLite, процесс Go с общим для клиентов WS-хабом и отдельный сервер MinIO. Файловая система Functions доступна для чтения, `/tmp` — временное пространство; это не постоянный диск для БД. [Vercel Runtimes](https://vercel.com/docs/functions/runtimes#file-system-support).

В Vercel уже есть WebSocket beta, но соединения ограничены временем функции и могут попадать на разные инстансы; общий хаб требует внешней координации. Эта инструкция сохраняет текущий Go/SQLite/MinIO и использует Vercel для Vue. [Официальное описание WS](https://vercel.com/kb/guide/do-vercel-serverless-functions-support-websocket-connections).

Схема: **браузер → `https://uwuto.example.com` → Caddy на VPS → `/api/*` в Go, остальные пути в Vercel**. Cookie и WebSocket остаются на одном origin. Домен указывает на VPS; пользователи открывают именно его.

## 1. Фронтенд в Vercel

Импортируйте приватный GitHub-репозиторий, разрешив Vercel доступ к нему. Параметры проекта: Root Directory `frontend`, Framework `Vite`, Node.js `22.x`, Install Command `npm ci`, Build Command `npm run build`, Output Directory `dist`. Это отдельный проект монорепозитория. [Monorepos](https://vercel.com/docs/monorepos), [Vite](https://vercel.com/docs/frameworks/frontend/vite).

`frontend/vercel.json` уже содержит fallback в `/index.html` для Vue Router. Типы API закоммичены, их генерация при деплое не требуется. Сохраните стабильный Production URL вида `PROJECT.vercel.app`; замените им шаблон ниже. [SPA deep links](https://vercel.com/docs/frameworks/frontend/vite#using-vite-to-make-spas).

Production URL должен открываться без страницы Vercel Authentication: иначе прокси получит её вместо SPA. Настройте это в Settings → Deployment Protection для production. Секреты бэкенда в Vercel и переменные `VITE_*` не добавляйте. [Deployment Protection](https://vercel.com/docs/deployment-protection).

## 2. Бэкенд и MinIO на Linux VPS

Нужны Git-доступ к приватному репозиторию, Go 1.27+, Docker Compose и Caddy. Ниже замените GitHub URL, домен и все пароли; команды выполняются обычным пользователем с `sudo`.

```sh
sudo install -d -o "$USER" /srv/uwuto
git clone git@github.com:tortiluaDev/UwUto.git /srv/uwuto
cd /srv/uwuto/backend
mkdir -p ../work
CGO_ENABLED=0 go build -o ../work/uwuto ./cmd/server
sudo install -m 755 ../work/uwuto /usr/local/bin/uwuto
sudo useradd --system --user-group --home /var/lib/uwuto --shell /usr/sbin/nologin uwuto
sudo install -d -m 750 -o uwuto -g uwuto /var/lib/uwuto
sudo cp ../.env.example /etc/uwuto.env
sudo chmod 600 /etc/uwuto.env
sudoedit /etc/uwuto.env
```

В `/etc/uwuto.env` задайте значения ниже; `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `ADMIN_EMAIL`, `ADMIN_NAME`, `ADMIN_PASSWORD` заполните своими значениями. Пароль администратора — минимум 10 символов, секрет MinIO — длинная случайная строка. Файл остаётся только на сервере.

```dotenv
UWUTO_ADDR=127.0.0.1:8080
UWUTO_DB=/var/lib/uwuto/uwuto.db
UWUTO_WEB=/srv/uwuto/frontend/dist
COOKIE_SECURE=true
STUDENT_VERIFICATION_REQUIRED=false
MINIO_ENDPOINT=127.0.0.1:9000
MINIO_BUCKET=uwuto
MINIO_SECURE=false
```

Запустите хранилище: `sudo docker compose --env-file /etc/uwuto.env -f /srv/uwuto/compose.yaml up -d minio`. Его порты 9000/9001 остаются на loopback, данные — в volume `uwuto_minio_data`. Если закреплённый образ недоступен в registry, используйте свою проверенную сборку MinIO, как описано в основном README. Сам Go-сервер запускайте без `-seed-demo`.

Создайте `/etc/systemd/system/uwuto.service`:

```ini
[Unit]
Description=UwUto API
After=network-online.target docker.service
Wants=network-online.target
[Service]
User=uwuto
Group=uwuto
WorkingDirectory=/var/lib/uwuto
EnvironmentFile=/etc/uwuto.env
ExecStart=/usr/local/bin/uwuto
Restart=on-failure
RestartSec=3
UMask=0077
NoNewPrivileges=true
[Install]
WantedBy=multi-user.target
```

Запустите: `sudo systemctl daemon-reload` и `sudo systemctl enable --now uwuto`. Миграции Goose выполняются при старте автоматически. Проверка: `curl http://127.0.0.1:8080/api/health`; логи: `sudo journalctl -u uwuto -f`. Для Mac-сборки под Linux вместо локального бинарника используйте `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ...` (для ARM VPS — `arm64`).

## 3. Один публичный адрес через Caddy

Создайте DNS A/AAAA `uwuto.example.com` на адрес VPS, откройте входящие 80/443; 8080/9000/9001 снаружи не открывайте. Caddy получает и обновляет HTTPS-сертификат для домена автоматически. [Условия Automatic HTTPS](https://caddyserver.com/docs/automatic-https).

`/etc/caddy/Caddyfile`:

```caddyfile
uwuto.example.com {
    handle /api/* {
        reverse_proxy 127.0.0.1:8080
    }
    handle {
        reverse_proxy https://PROJECT.vercel.app {
            header_up Host {upstream_hostport}
            header_up -Cookie
        }
    }
}
```

`handle` сохраняет префикс `/api`; Caddy поддерживает WS upgrade и передаёт исходный Host в Go. Это нужно для cookie и проверки Origin. В ветке Vercel Host заменяется на адрес upstream; сессионная cookie туда не передаётся. [Маршруты handle](https://caddyserver.com/docs/caddyfile/directives/handle), [WS и заголовки reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).

Проверьте `sudo caddy validate --config /etc/caddy/Caddyfile`, затем `sudo systemctl reload caddy`. Откройте **`https://uwuto.example.com`**, зарегистрируйтесь и проверьте чат в двух браузерах. Сам `PROJECT.vercel.app` отдаёт только фронтенд: API и WS доступны через домен VPS. Vercel rewrite здесь используется только для SPA, WebSocket через Vercel не проксируется.

## Обновление и резервные копии

Vercel обновляет фронтенд после push в production-ветку. На VPS выполните `git pull --ff-only`, соберите новый бинарник, остановите `uwuto`, замените `/usr/local/bin/uwuto` и запустите службу. Перед обновлением сделайте копию: остановите API и скопируйте весь `/var/lib/uwuto` в отдельное место, затем запустите API; так WAL-файлы не разойдутся с основной БД. Не копируйте только активный `.db` и не используйте миграцию Down для рабочей базы. Отдельно сохраняйте snapshot volume `uwuto_minio_data` при остановленном MinIO и защищённую копию `/etc/uwuto.env`.

Более простой вариант: собрать Vue на том же VPS, оставить `UWUTO_WEB=/srv/uwuto/frontend/dist` и заменить обе ветки Caddy на `reverse_proxy 127.0.0.1:8080`. Go уже умеет отдавать SPA; Vercel тогда не нужен.
