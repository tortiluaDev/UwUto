# Uwuto — текущая спецификация MVP

## Цель
Локальный монорепозиторий студенческого сервиса обмена услугами ДГТУ. Приоритет ИиВТ, доступность всем факультетам. Акцент на знакомствах и личных встречах в вузе; бесплатные услуги для портфолио.

## Согласовано
- Go + chi; SQLite; миграции Goose; MinIO; Vue + Vite. Без ORM и UI-кита.
- Вход по email и паролю, серверные сессии с HttpOnly cookie.
- Администратор проверяет студенческий очно; фото документов не храним. До проверки доступны профиль и статус заявки.
- Предложения и запросы услуг; бесплатно / фиксированная цена (целые копейки RUB) / договорная.
- Лента, категории, поиск, фильтры, сортировки, избранное, создание/редактирование/закрытие объявления, фотографии.
- Личные текстовые диалоги по объявлению. Встречи согласуются текстом, arrangements исключена по решению пользователя.
- Профиль, интересы, факультет, группа, предпочитаемый корпус.
- Рекомендации: интерес +4, факультет +2, совпадение предпочитаемого корпуса +1, возраст до 7 суток +1; затем свежесть и id. Свои и закрытые исключены; без интересов — свежие.
- Отзывы и рейтинг обязательны.
- Визуальный ориентир — Авито: светлая доска объявлений, голубой акцент, поиск и карточки. Собственная айдентика Uwuto.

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

## План / текущий статус
1. Опрос завершён: схема, рекомендации, зависимости, тесты, отзывы согласованы.
2. Подготовка: SPEC, Git, контракты и изолированные worktree для независимых частей.
3. Реализация вертикальными срезами red → green через согласованные границы; миграции и seed справочников.
4. Интерфейс, интеграция, тесты API, сборка, ручная проверка в браузере.
5. Проверка диффов воркеров, локальные коммиты, инструкция запуска и демонстрации.

Docker CLI установлен, daemon сейчас недоступен. MinIO будет в compose; реальная проверка фото потребует запуска хранилища.
