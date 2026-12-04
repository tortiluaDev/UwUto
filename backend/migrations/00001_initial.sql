-- +goose Up
CREATE TABLE faculties (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
CREATE TABLE categories (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
CREATE TABLE users (
 id INTEGER PRIMARY KEY AUTOINCREMENT, email TEXT NOT NULL COLLATE NOCASE UNIQUE,
 password_hash TEXT NOT NULL, name TEXT NOT NULL, faculty_id INTEGER NOT NULL REFERENCES faculties(id),
 student_group TEXT NOT NULL DEFAULT '', bio TEXT NOT NULL DEFAULT '', campus TEXT NOT NULL DEFAULT '',
 avatar_key TEXT NOT NULL DEFAULT '', role TEXT NOT NULL DEFAULT 'student' CHECK(role IN ('student','admin')),
 verified INTEGER NOT NULL DEFAULT 0 CHECK(verified IN (0,1)), created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE TABLE student_verifications (
 id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL REFERENCES users(id),
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected')),
 reason TEXT NOT NULL DEFAULT '', reviewer_id INTEGER REFERENCES users(id),
 created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')), reviewed_at TEXT
);
CREATE UNIQUE INDEX one_pending_verification ON student_verifications(user_id) WHERE status='pending';
CREATE TABLE sessions (token_hash TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, expires_at TEXT NOT NULL);
CREATE INDEX sessions_expiry ON sessions(expires_at);
CREATE TABLE user_interests (user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, category_id INTEGER NOT NULL REFERENCES categories(id), PRIMARY KEY(user_id, category_id));
CREATE TABLE uploads (key TEXT PRIMARY KEY, owner_id INTEGER NOT NULL REFERENCES users(id), content_type TEXT NOT NULL, size INTEGER NOT NULL CHECK(size>0), created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')));
CREATE TABLE listings (
 id INTEGER PRIMARY KEY AUTOINCREMENT, author_id INTEGER NOT NULL REFERENCES users(id),
 kind TEXT NOT NULL CHECK(kind IN ('offer','request')), title TEXT NOT NULL, description TEXT NOT NULL,
 category_id INTEGER NOT NULL REFERENCES categories(id), price_mode TEXT NOT NULL CHECK(price_mode IN ('free','fixed','negotiable')),
 price_minor INTEGER NOT NULL DEFAULT 0 CHECK(price_minor>=0), campus TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','closed')),
 created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')), updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
 CHECK(price_mode='fixed' OR price_minor=0)
);
CREATE INDEX listings_feed ON listings(status, created_at DESC, id DESC);
CREATE INDEX listings_category ON listings(category_id,status);
CREATE INDEX listings_author ON listings(author_id);
CREATE TABLE listing_photos (listing_id INTEGER NOT NULL REFERENCES listings(id) ON DELETE CASCADE, object_key TEXT NOT NULL REFERENCES uploads(key), position INTEGER NOT NULL, PRIMARY KEY(listing_id,object_key), UNIQUE(listing_id,position));
CREATE TABLE favorites (user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, listing_id INTEGER NOT NULL REFERENCES listings(id) ON DELETE CASCADE, PRIMARY KEY(user_id,listing_id));
CREATE TABLE conversations (
 id INTEGER PRIMARY KEY AUTOINCREMENT, listing_id INTEGER NOT NULL REFERENCES listings(id),
 initiator_id INTEGER NOT NULL REFERENCES users(id), owner_id INTEGER NOT NULL REFERENCES users(id),
 created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')), CHECK(initiator_id<>owner_id), UNIQUE(listing_id,initiator_id)
);
CREATE TABLE messages (
 id INTEGER PRIMARY KEY AUTOINCREMENT, conversation_id INTEGER NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
 sender_id INTEGER NOT NULL REFERENCES users(id), body TEXT NOT NULL CHECK(length(body) BETWEEN 1 AND 4000),
 created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')), read_at TEXT
);
CREATE INDEX messages_conversation ON messages(conversation_id,id);
CREATE TABLE reviews (
 id INTEGER PRIMARY KEY AUTOINCREMENT, conversation_id INTEGER NOT NULL REFERENCES conversations(id),
 author_id INTEGER NOT NULL REFERENCES users(id), recipient_id INTEGER NOT NULL REFERENCES users(id),
 rating INTEGER NOT NULL CHECK(rating BETWEEN 1 AND 5), body TEXT NOT NULL CHECK(length(body) BETWEEN 1 AND 2000),
 created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')), CHECK(author_id<>recipient_id), UNIQUE(conversation_id,author_id)
);
CREATE INDEX reviews_recipient ON reviews(recipient_id);
INSERT INTO faculties(id,name) VALUES (1,'Информатика и вычислительная техника'),(2,'Архитектура и дизайн'),(3,'Экономика и управление'),(4,'Машиностроение'),(5,'Другой факультет');
INSERT INTO categories(id,name) VALUES (1,'Разработка'),(2,'Дизайн'),(3,'Помощь с учёбой'),(4,'Фото и видео'),(5,'Языки'),(6,'Бытовая помощь'),(7,'Другое');

-- +goose Down
DROP TABLE reviews;
DROP TABLE messages;
DROP TABLE conversations;
DROP TABLE favorites;
DROP TABLE listing_photos;
DROP TABLE listings;
DROP TABLE uploads;
DROP TABLE user_interests;
DROP TABLE sessions;
DROP TABLE student_verifications;
DROP TABLE users;
DROP TABLE categories;
DROP TABLE faculties;
