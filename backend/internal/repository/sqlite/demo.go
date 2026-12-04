package sqlite

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

//go:embed demo_data.json
var demoData []byte

type demoUser struct {
	Email     string `json:"email"`
	Name      string `json:"name"`
	Group     string `json:"group"`
	Bio       string `json:"bio"`
	Campus    string `json:"campus"`
	Faculty   int    `json:"faculty"`
	Interests []int  `json:"interests"`
}
type demoListing struct {
	Email       string `json:"email"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       string `json:"price"`
	Campus      string `json:"campus"`
	Category    int    `json:"category"`
	Amount      int64  `json:"amount"`
}

// SeedDemo is opt-in. The fictional accounts are not real user-test results.
// Refresh their descriptions while preserving existing passwords, avatars,
// verification decisions and any listings already edited by their owners.
func (r *Repository) SeedDemo(ctx context.Context) error {
	var data struct {
		Users    []demoUser    `json:"users"`
		Listings []demoListing `json:"listings"`
	}
	if err := json.Unmarshal(demoData, &data); err != nil {
		return fmt.Errorf("decode demo fixture: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("UwutoDemo123!"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, u := range data.Users {
		_, err = tx.ExecContext(ctx, `INSERT INTO users(email,password_hash,name,faculty_id,student_group,bio,campus,verified) VALUES(?,?,?,?,?,?,?,1)
   ON CONFLICT(email) DO UPDATE SET name=excluded.name,faculty_id=excluded.faculty_id,student_group=excluded.student_group,bio=excluded.bio,campus=excluded.campus`, u.Email, string(hash), u.Name, u.Faculty, u.Group, u.Bio, u.Campus)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO student_verifications(user_id,status,reason) SELECT id,'approved','Демонстрационная учётная запись' FROM users u WHERE email=? AND verified=1 AND NOT EXISTS(SELECT 1 FROM student_verifications WHERE user_id=u.id)`, u.Email)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM user_interests WHERE user_id=(SELECT id FROM users WHERE email=?)`, u.Email); err != nil {
			return err
		}
		for _, category := range u.Interests {
			if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO user_interests(user_id,category_id) SELECT id,? FROM users WHERE email=?`, category, u.Email); err != nil {
				return err
			}
		}
	}
	for _, l := range data.Listings {
		_, err = tx.ExecContext(ctx, `INSERT INTO listings(author_id,kind,title,description,category_id,price_mode,price_minor,campus) SELECT id,?,?,?,?,?,?,? FROM users u WHERE email=? AND NOT EXISTS(SELECT 1 FROM listings WHERE author_id=u.id AND title=?)`, l.Kind, l.Title, l.Description, l.Category, l.Price, l.Amount, l.Campus, l.Email, l.Title)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
