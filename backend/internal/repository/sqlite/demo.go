package sqlite

import (
	"context"
	"golang.org/x/crypto/bcrypt"
)

// SeedDemo is opt-in. It never runs as part of normal server startup.
func (r *Repository) SeedDemo(ctx context.Context) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("UwutoDemo123!"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	users := []struct {
		email, name, group, bio, campus string
		faculty                         int
	}{{"anya@demo.uwuto.local", "Аня Соколова", "ВИ-31", "Начинающий дизайнер. Собираю портфолио, люблю понятные интерфейсы.", "Главный корпус", 1}, {"maks@demo.uwuto.local", "Максим Волков", "ВИ-41", "Пишу на Go и Vue. Помогу разобраться с первым проектом.", "Корпус №7", 1}, {"dasha@demo.uwuto.local", "Даша Миронова", "ЭУ-22", "Объясняю математику простыми словами и помогаю с английским.", "Главный корпус", 3}, {"ilya@demo.uwuto.local", "Илья Ковалёв", "АД-21", "Фотографирую студенческие события. Делаю первые съёмки для портфолио.", "Главный корпус", 2}}
	for _, u := range users {
		if _, err = tx.ExecContext(ctx, `INSERT INTO users(email,password_hash,name,faculty_id,student_group,bio,campus,verified) VALUES(?,?,?,?,?,?,?,1) ON CONFLICT(email) DO NOTHING`, u.email, string(hash), u.name, u.faculty, u.group, u.bio, u.campus); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO student_verifications(user_id,status,reason) SELECT id,'approved','Демонстрационная учётная запись' FROM users u WHERE email=? AND NOT EXISTS(SELECT 1 FROM student_verifications WHERE user_id=u.id)`, u.email); err != nil {
			return err
		}
	}
	listings := []struct {
		email, kind, title, description, price, campus string
		category                                       int
		amount                                         int64
	}{{users[0].email, "offer", "Сделаю дизайн сайта для портфолио", "Разработаю небольшой лендинг в Figma. Вместе обсудим задачу в главном корпусе, покажу макет и объясню решения. Первые проекты бесплатно.", "free", "Главный корпус", 2, 0}, {users[1].email, "offer", "Помогу разобраться с Go и Vue", "Разберём ошибки в твоём проекте, настроим API и подключим интерфейс. Не делаю работу за тебя: объясняю на понятных примерах. Встреча в корпусе №7.", "fixed", "Корпус №7", 1, 50000}, {users[2].email, "offer", "Объясню матан перед зачётом", "Разберём производные, интегралы и типовые задачи. Возьми свой список тем. Можно заниматься вдвоём в библиотеке университета.", "fixed", "Главный корпус", 3, 30000}, {users[3].email, "offer", "Портретная съёмка в университете", "Хочу пополнить портфолио живыми студенческими портретами. 30 минут съёмки, 10 обработанных фотографий. Договоримся о встрече в кампусе.", "free", "Главный корпус", 4, 0}, {users[0].email, "request", "Ищу разработчика для совместного проекта", "Есть макет студенческого сервиса. Ищу человека, который поможет собрать рабочий прототип на Vue. Обсудим роли и познакомимся на перемене.", "negotiable", "Главный корпус", 1, 0}, {users[2].email, "offer", "Практика разговорного английского", "Помогу заговорить увереннее: обсудим учёбу, работу и интересы. Подготовим короткую самопрезентацию для собеседования.", "fixed", "Главный корпус", 5, 25000}, {users[1].email, "request", "Нужен дизайнер презентации проекта", "Ищу помощь с оформлением 8–10 слайдов для защиты. Текст и структура готовы. Хотелось бы вместе обсудить оформление после пар.", "negotiable", "Корпус №7", 2, 0}, {users[3].email, "offer", "Помогу настроить ноутбук для учёбы", "Установим нужные программы, настроим редактор и резервное копирование. Встретимся в университете, покажу всё по шагам.", "free", "Главный корпус", 6, 0}}
	for _, l := range listings {
		if _, err = tx.ExecContext(ctx, `INSERT INTO listings(author_id,kind,title,description,category_id,price_mode,price_minor,campus) SELECT id,?,?,?,?,?,?,? FROM users u WHERE email=? AND NOT EXISTS(SELECT 1 FROM listings WHERE author_id=u.id AND title=?)`, l.kind, l.title, l.description, l.category, l.price, l.amount, l.campus, l.email, l.title); err != nil {
			return err
		}
	}
	for _, c := range []int{1, 2, 3} {
		if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO user_interests(user_id,category_id) SELECT id,? FROM users WHERE email=?`, c, users[0].email); err != nil {
			return err
		}
	}
	return tx.Commit()
}
