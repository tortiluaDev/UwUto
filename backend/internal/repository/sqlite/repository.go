package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"strings"
	"time"
	"uwuto/backend/internal/domain"
	"uwuto/backend/migrations"
)

type Repository struct{ db *sql.DB }

func Open(path string) (*Repository, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{"PRAGMA foreign_keys=ON", "PRAGMA journal_mode=WAL", "PRAGMA busy_timeout=5000"} {
		if _, err = db.Exec(pragma); err != nil {
			db.Close()
			return nil, err
		}
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations.FS)
	if err != nil {
		db.Close()
		return nil, err
	}
	if _, err = provider.Up(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return &Repository{db: db}, nil
}
func (r *Repository) Close() error { return r.db.Close() }
func (r *Repository) Down(ctx context.Context) error {
	p, err := goose.NewProvider(goose.DialectSQLite3, r.db, migrations.FS)
	if err != nil {
		return err
	}
	_, err = p.Down(ctx)
	return err
}
func mapErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		v := err.Error()
		if strings.Contains(v, "UNIQUE constraint") {
			return domain.ErrConflict
		}
		if strings.Contains(v, "FOREIGN KEY") || strings.Contains(v, "CHECK constraint") {
			return fmt.Errorf("%w: неизвестный справочник или некорректное значение", domain.ErrInvalid)
		}
	}
	return err
}
func (r *Repository) Meta(ctx context.Context) (domain.Meta, error) {
	m := domain.Meta{Faculties: []domain.Named{}, Categories: []domain.Named{}}
	for _, p := range []struct {
		name string
		to   *[]domain.Named
	}{{"faculties", &m.Faculties}, {"categories", &m.Categories}} {
		rows, err := r.db.QueryContext(ctx, "SELECT id,name FROM "+p.name+" ORDER BY id")
		if err != nil {
			return m, err
		}
		for rows.Next() {
			var n domain.Named
			if err = rows.Scan(&n.ID, &n.Name); err != nil {
				rows.Close()
				return m, err
			}
			*p.to = append(*p.to, n)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return m, err
		}
	}
	return m, nil
}
func (r *Repository) CreateUser(ctx context.Context, in domain.RegisterInput, hash string) (domain.User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "INSERT INTO users(email,password_hash,name,faculty_id,student_group) VALUES(?,?,?,?,?)", in.Email, hash, in.Name, in.FacultyID, in.StudentGroup)
	if err != nil {
		return domain.User{}, mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.User{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO student_verifications(user_id) VALUES(?)", id); err != nil {
		return domain.User{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.User{}, err
	}
	return r.User(ctx, id)
}
func (r *Repository) Password(ctx context.Context, email string) (int64, string, error) {
	var id int64
	var hash string
	err := r.db.QueryRowContext(ctx, "SELECT id,password_hash FROM users WHERE email=?", email).Scan(&id, &hash)
	return id, hash, mapErr(err)
}
func (r *Repository) User(ctx context.Context, id int64) (domain.User, error) {
	u := domain.User{Interests: []int64{}}
	err := r.db.QueryRowContext(ctx, `SELECT u.id,u.email,u.name,u.faculty_id,u.student_group,u.bio,u.campus,u.avatar_key,u.role,u.verified, COALESCE((SELECT AVG(rating) FROM reviews WHERE recipient_id=u.id),0), (SELECT COUNT(*) FROM reviews WHERE recipient_id=u.id), COALESCE((SELECT status FROM student_verifications WHERE user_id=u.id ORDER BY id DESC LIMIT 1),'none'),COALESCE((SELECT reason FROM student_verifications WHERE user_id=u.id ORDER BY id DESC LIMIT 1),'') FROM users u WHERE u.id=?`, id).Scan(&u.ID, &u.Email, &u.Name, &u.FacultyID, &u.StudentGroup, &u.Bio, &u.Campus, &u.AvatarKey, &u.Role, &u.Verified, &u.Rating, &u.ReviewCount, &u.VerificationStatus, &u.VerificationReason)
	if err != nil {
		return u, mapErr(err)
	}
	rows, err := r.db.QueryContext(ctx, "SELECT category_id FROM user_interests WHERE user_id=? ORDER BY category_id", id)
	if err != nil {
		return u, err
	}
	defer rows.Close()
	for rows.Next() {
		var v int64
		if err = rows.Scan(&v); err != nil {
			return u, err
		}
		u.Interests = append(u.Interests, v)
	}
	if u.AvatarKey != "" {
		u.AvatarURL = "/api/media/" + u.AvatarKey
	}
	return u, rows.Err()
}
func (r *Repository) SaveSession(ctx context.Context, hash string, id int64, expires string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<=?", time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "INSERT INTO sessions(token_hash,user_id,expires_at) VALUES(?,?,?)", hash, id, expires)
	return err
}
func (r *Repository) Session(ctx context.Context, hash string) (domain.User, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, "SELECT user_id FROM sessions WHERE token_hash=? AND expires_at>?", hash, time.Now().UTC().Format(time.RFC3339Nano)).Scan(&id)
	if err != nil {
		return domain.User{}, domain.ErrUnauthorized
	}
	return r.User(ctx, id)
}
func (r *Repository) DeleteSession(ctx context.Context, hash string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=?", hash)
	return err
}
func (r *Repository) UpdateProfile(ctx context.Context, id int64, in domain.ProfileInput) (domain.User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, err
	}
	defer tx.Rollback()
	var oldName, oldGroup, role string
	var oldFaculty int64
	var verified bool
	if err = tx.QueryRowContext(ctx, "SELECT name,faculty_id,student_group,role,verified FROM users WHERE id=?", id).Scan(&oldName, &oldFaculty, &oldGroup, &role, &verified); err != nil {
		return domain.User{}, mapErr(err)
	}
	recheck := verified && role != "admin" && (oldName != in.Name || oldFaculty != in.FacultyID || oldGroup != in.StudentGroup)
	if recheck {
		if _, err = tx.ExecContext(ctx, "UPDATE users SET verified=0 WHERE id=?", id); err != nil {
			return domain.User{}, err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO student_verifications(user_id) VALUES(?)", id); err != nil {
			return domain.User{}, mapErr(err)
		}
	}
	if in.AvatarKey != "" {
		var n int
		if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM uploads WHERE key=? AND owner_id=?", strings.TrimPrefix(in.AvatarKey, "/api/media/"), id).Scan(&n); err != nil {
			return domain.User{}, err
		}
		if n != 1 {
			return domain.User{}, domain.ErrForbidden
		}
	}
	_, err = tx.ExecContext(ctx, "UPDATE users SET name=?,faculty_id=?,student_group=?,bio=?,campus=?,avatar_key=? WHERE id=?", in.Name, in.FacultyID, in.StudentGroup, in.Bio, in.Campus, strings.TrimPrefix(in.AvatarKey, "/api/media/"), id)
	if err != nil {
		return domain.User{}, mapErr(err)
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM user_interests WHERE user_id=?", id); err != nil {
		return domain.User{}, err
	}
	for _, cat := range in.Interests {
		if _, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO user_interests(user_id,category_id) VALUES(?,?)", id, cat); err != nil {
			return domain.User{}, mapErr(err)
		}
	}
	if err = tx.Commit(); err != nil {
		return domain.User{}, err
	}
	return r.User(ctx, id)
}
func (r *Repository) RequestVerification(ctx context.Context, id int64) error {
	var verified bool
	if err := r.db.QueryRowContext(ctx, "SELECT verified FROM users WHERE id=?", id).Scan(&verified); err != nil {
		return mapErr(err)
	}
	if verified {
		return domain.ErrConflict
	}
	_, err := r.db.ExecContext(ctx, "INSERT INTO student_verifications(user_id) VALUES(?)", id)
	return mapErr(err)
}
func (r *Repository) Verifications(ctx context.Context) ([]domain.Verification, error) {
	items := []domain.Verification{}
	rows, err := r.db.QueryContext(ctx, `SELECT v.id,u.id,u.name,u.email,u.faculty_id,u.student_group,v.status,v.reason,v.created_at FROM student_verifications v JOIN users u ON u.id=v.user_id WHERE v.status='pending' ORDER BY v.id`)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var v domain.Verification
		if err = rows.Scan(&v.ID, &v.UserID, &v.Name, &v.Email, &v.FacultyID, &v.StudentGroup, &v.Status, &v.Reason, &v.CreatedAt); err != nil {
			return items, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}
func (r *Repository) DecideVerification(ctx context.Context, id, adminID int64, approve bool, reason string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var userID int64
	if err = tx.QueryRowContext(ctx, "SELECT user_id FROM student_verifications WHERE id=? AND status='pending'", id).Scan(&userID); err != nil {
		return mapErr(err)
	}
	status := "rejected"
	if approve {
		status = "approved"
	}
	_, err = tx.ExecContext(ctx, "UPDATE student_verifications SET status=?,reason=?,reviewer_id=?,reviewed_at=? WHERE id=?", status, reason, adminID, time.Now().UTC().Format(time.RFC3339Nano), id)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE users SET verified=? WHERE id=?", approve, userID)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *Repository) BootstrapAdmin(ctx context.Context, email, hash, name string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO users(email,password_hash,name,faculty_id,role,verified) VALUES(?,?,?,1,'admin',1) ON CONFLICT(email) DO UPDATE SET role='admin',verified=1,password_hash=excluded.password_hash`, email, hash, name)
	return mapErr(err)
}
