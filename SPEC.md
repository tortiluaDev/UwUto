# UwUto — текущая спецификация MVP

## Цель
Локальный монорепозиторий студенческого сервиса обмена услугами ДГТУ. Приоритет ИиВТ, доступность всем факультетам. Акцент на знакомствах и личных встречах в вузе; бесплатные услуги для портфолио.

## Согласовано
- Go + chi; SQLite; миграции Goose; MinIO; Vue + Vite. Без ORM и UI-кита.
- Вход по email и паролю, серверные сессии с HttpOnly cookie.
- Сейчас регистрация свободная: STUDENT_VERIFICATION_REQUIRED=false. Все авторизованные пользователи сразу имеют доступ, включая ранее ожидавших проверки. Очная проверка администратором сохранена как включаемый режим; фото документов не храним, статус verified не подделывается.
- Предложения и запросы услуг; бесплатно / фиксированная цена (целые копейки RUB) / договорная.
- Лента, категории, поиск, фильтры, сортировки, избранное, создание/редактирование/закрытие объявления, фотографии.
- Личные текстовые диалоги по объявлению. Встречи согласуются текстом, arrangements исключена по решению пользователя.
- Профиль, интересы, факультет, группа, предпочитаемый корпус.
- Рекомендации: интерес +4, факультет +2, совпадение предпочитаемого корпуса +1, возраст до 7 суток +1; затем свежесть и id. Свои и закрытые исключены; без интересов — свежие.
- Отзывы и рейтинг обязательны.
- Визуальный ориентир — Авито: светлая доска объявлений, голубой акцент, поиск и карточки. Собственная айдентика UwUto.

## Дополнительные согласованные решения
- Дополнительные зависимости согласованы: modernc.org/sqlite, minio-go, x/crypto/bcrypt, vue-router, TanStack Vue Query, openapi-fetch; openapi-typescript для генерации типов.
- Согласованные границы TDD: HTTP API auth/verification/access/listings/recommendations/reviews; затем браузерные сценарии.
- Согласованное право отзыва: взаимная переписка, один отзыв на участника диалога, 1–5 и текст. Это подтверждает контакт, не выполнение.

## Данные
faculties, users, student_verifications, sessions, categories, user_interests, listings, listing_photos, favorites, conversations, messages, reviews. Все связи с внешними ключами; уникальности email, пары диалога, избранного и автора отзыва в диалоге. Ключи объектов MinIO вместо файлов в SQLite. Средний рейтинг вычисляется из reviews.

## Архитектура и контракты
Бэкенд: HTTP → сервисы → интерфейсы репозиториев → SQLite; хранилище фото отдельным адаптером. Фронтенд: базовая FSD (app/pages/widgets/features/entities/shared), TanStack Vue Query для серверного состояния, openapi-fetch с генерируемыми из api/openapi.json типами. Дополнительно uploads хранит владельца ключа, MIME и размер для защиты вложений.

backend/ — Go модуль, cmd/server, internal/app, migrations. frontend/ — Vue SPA. /api/* — JSON, ошибки {error:string}; идентификаторы — integer, даты UTC ISO8601. Списки возвращаются массивами, кроме /api/listings: {items,total,page,page_size}. Денежные значения price_minor. GET /api/meta — {faculties,categories}; GET /api/me — профиль или 401. Объект пользователя: id,name,email,faculty_id,student_group,bio,campus,verified,role,interests:integer[],rating,review_count. Listing: id,author_id,author_name,author_faculty_id,kind,title,description,category_id,price_mode,price_minor,campus,status,created_at,photos:string[],favorite,score. Цена: free|fixed|negotiable; kind: offer|request; status: active|closed. Авторизованные изменения через same-origin fetch, cookie и проверку Origin. Фото — POST multipart /api/uploads (file), ответ {key,url}; сохранение photos:string[] ключей при записи объявления.

API: POST /api/auth/register, /login, /logout. PATCH /api/me. GET /api/users/{id}; GET /api/users/{id}/reviews. POST /api/verifications; GET /api/admin/verifications; POST /api/admin/verifications/{id} body {approve,reason}. GET/POST /api/listings; GET/PATCH/DELETE /api/listings/{id}; PUT/DELETE /api/listings/{id}/favorite. GET /api/favorites. GET/POST /api/conversations (POST {listing_id}); GET/POST /api/conversations/{id}/messages (POST {body}); POST /api/conversations/{id}/reviews ({rating,body}). GET /api/recommendations. GET /api/media/{key...}. Ограничение участников чатов и владельцев объявлений обязательно на сервере.

## Мобильный интерфейс и проверки
Пользователь уточнил: только телефоны. Основная ширина 390px, резиновый диапазон 320–480px, на широком экране мобильная колонка по центру. Тесты минимальные: важные HTTP-контракты и короткий проход основных мобильных экранов.

## Текущая задача — WebSocket чат
Пользователь согласовал github.com/coder/websocket для Go. Во Vue — встроенный WebSocket без дополнительных зависимостей. История по HTTP, отправка/доставка/прочтение — WS. Без polling. Согласованы минимальные интеграционные проверки WS: авторизация, приватность диалогов, доставка второму участнику, восстановление истории после разрыва; сборка и короткая браузерная проверка.

### Контракт
GET /api/chat/ws — одна авторизованная WS-сессия на вкладку пользователя; проверка verified требуется только при STUDENT_VERIFICATION_REQUIRED=true, cookie uwuto_session, same-origin. WS URL протокол ws/wss соответствует странице. Сохраняются текущие сервисы и репозитории SQLite, миграция не нужна.
Клиент: message.send {request_id,conversation_id,body}; messages.read {request_id,conversation_id,through_id}.
Сервер: ready; ack {request_id,message?}; error {request_id,code,error}; message.created {message}; messages.read {conversation_id,reader_id,through_id,read_at}; conversations.changed.
Тип в поле type. request_id — уникальная строка на команду, используется для ответа, автоматический повтор отправки после потери подтверждения не выполняется во избежание дублей. HTTP POST messages оставляется совместимым и публикует событие; HTTP создание диалога/отзыва публикует conversations.changed только участникам. История GET messages становится чтением без изменения read_at; отметка прочтения — явная WS-команда с through_id, без отметки сообщений, пришедших позже отображённых.

### Поведение
- Сообщение сохраняется в SQLite перед публикацией. Сервер проверяет участников каждой команды.
- Вкладка получает только свои события, выход закрывает соединение; потеря статуса студента закрывает его только при включённой обязательной проверке. Origin проверяется на handshake; лимиты размера, heartbeat, bounded queues и таймаут записи.
- После ready/переподключения повторно загружаются диалоги и активная история, потерянные события восстанавливаются из БД. Кеш TanStack Query обновляется без дублей; сообщение приходит даже при открытом списке диалогов.
- Кнопка отправки отключена до соединения, ошибка сохраняет введённый текст; нет неограниченной очереди отправок офлайн.
- Два независимых worktree: ws-backend и ws-frontend. Перед объединением — просмотр диффов.

### План / текущий статус
- Согласованные WebSocket-команды и серверные события реализованы; polling удалён. История HTTP без побочного изменения read_at; явное прочтение через WS.
- Регистрация свободная по умолчанию; flag STUDENT_VERIFICATION_REQUIRED=false. Старые ожидающие проверки аккаунты имеют доступ, verified не подделывается.
- Поле ввода и блок отзывов закреплены внизу чата над навигацией, прокручивается история; учтён visualViewport телефона.
- Изолированные worktree ws-backend и ws-frontend объединены после просмотра диффов.
- Все7 API/WS-тестов прошли; сборки Go/Vite и TypeScript check прошли. Короткий браузерный проход390×844: соединение «На связи», закреплённый ввод, ошибки консоли отсутствуют.
- Локальный сервер перезапущен, текущая SQLite база и созданные пользователем объявления сохранены.
- Пользователь дополнительно поручил создать приватный GitHub-репозиторий в текущем профиле, связать origin и отправить весь код, а также написать инструкцию Vercel. Целевой аккаунт уточнён пользователем: tortiluaDev. Ошибочно создан пустой private rechi-brand/UwUto, код не отправлялся; origin удалён. Удаление пока403 (требуется delete_repo), вход tortiluaDev не выполнен. .env, SQLite, MinIO данные и зависимости исключены из Git.
- Инструкция размещения: фронтенд Vercel + текущий Go/SQLite/MinIO на отдельном Linux-сервере, общий домен через Caddy для HTTP/cookie/WS. Полный текущий стек в Vercel Functions не переносится без изменения архитектуры. Реальный деплой не запрошен, только инструкция.
- Далее: завершить руководство, отправить main в приватный origin и проверить соответствие локального/удалённого коммита.

Пользователь хочет весь стек на одной бесплатной платформе; варианты исследуются отдельно, деплой не выбран и не выполнялся.

## GitHub — актуальное поручение
Пользователь подтвердил вход tortiluaDev и изменил видимость на публичную. Целевой репозиторий: https://github.com/tortiluaDev/UwUto. Отправляется main со всем исходным кодом и историей интеграций; .env, SQLite, MinIO данные, node_modules и сборки не включаются. Авторизация tortiluaDev подтверждена через gh api user. Предыдущий пустой rechi-brand/UwUto остаётся отдельной незавершённой очисткой: удаление отвергнуто GitHub из-за отсутствия delete_repo, код туда не отправлялся.
