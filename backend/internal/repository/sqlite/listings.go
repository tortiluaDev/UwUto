package sqlite

import (
	"context"
	"strings"
	"time"
	"uwuto/backend/internal/domain"
)

const listingColumns = `l.id,l.author_id,u.name,u.faculty_id,l.kind,l.title,l.description,l.category_id,l.price_mode,l.price_minor,l.campus,l.status,l.created_at,l.updated_at`

func scanListing(scanner interface{ Scan(...any) error }) (domain.Listing, error) {
	var l domain.Listing
	l.Photos = []string{}
	err := scanner.Scan(&l.ID, &l.AuthorID, &l.AuthorName, &l.AuthorFacultyID, &l.Kind, &l.Title, &l.Description, &l.CategoryID, &l.PriceMode, &l.PriceMinor, &l.Campus, &l.Status, &l.CreatedAt, &l.UpdatedAt, &l.Favorite, &l.Score)
	return l, mapErr(err)
}
func (r *Repository) photos(ctx context.Context, id int64) ([]string, error) {
	items := []string{}
	rows, err := r.db.QueryContext(ctx, "SELECT object_key FROM listing_photos WHERE listing_id=? ORDER BY position", id)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			return items, err
		}
		items = append(items, "/api/media/"+key)
	}
	return items, rows.Err()
}
func (r *Repository) Listing(ctx context.Context, id, userID int64) (domain.Listing, error) {
	l, err := scanListing(r.db.QueryRowContext(ctx, "SELECT "+listingColumns+",EXISTS(SELECT 1 FROM favorites WHERE user_id=? AND listing_id=l.id),0 FROM listings l JOIN users u ON u.id=l.author_id WHERE l.id=?", userID, id))
	if err != nil {
		return l, err
	}
	l.Photos, err = r.photos(ctx, id)
	return l, err
}
func (r *Repository) Listings(ctx context.Context, u domain.User, f domain.ListingFilter) (domain.ListingPage, error) {
	page := domain.ListingPage{Items: []domain.Listing{}, Page: f.Page, PageSize: f.PageSize}
	where := []string{"l.status='active'"}
	args := []any{}
	if f.AuthorID > 0 {
		where = []string{"l.author_id=?"}
		args = append(args, f.AuthorID)
	}
	if f.Recommended {
		where = append(where, "l.author_id<>?")
		args = append(args, u.ID)
	}
	if f.Q != "" {
		where = append(where, "(l.title LIKE ? ESCAPE '\\' OR l.description LIKE ? ESCAPE '\\')")
		v := "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(f.Q) + "%"
		args = append(args, v, v)
	}
	for _, item := range []struct {
		column  string
		value   any
		include bool
	}{{"l.category_id", f.CategoryID, f.CategoryID > 0}, {"u.faculty_id", f.FacultyID, f.FacultyID > 0}, {"l.kind", f.Kind, f.Kind != ""}, {"l.price_mode", f.PriceMode, f.PriceMode != ""}, {"l.campus", f.Campus, f.Campus != ""}} {
		if item.include {
			where = append(where, item.column+"=?")
			args = append(args, item.value)
		}
	}
	if f.Favorites {
		where = append(where, "EXISTS(SELECT 1 FROM favorites WHERE user_id=? AND listing_id=l.id)")
		args = append(args, u.ID)
	}
	if f.MinPrice != nil {
		where = append(where, "l.price_mode<>'negotiable' AND l.price_minor>=?")
		args = append(args, *f.MinPrice)
	}
	if f.MaxPrice != nil {
		where = append(where, "l.price_mode<>'negotiable' AND l.price_minor<=?")
		args = append(args, *f.MaxPrice)
	}
	from := " FROM listings l JOIN users u ON u.id=l.author_id WHERE " + strings.Join(where, " AND ")
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*)"+from, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	score := `(CASE WHEN EXISTS(SELECT 1 FROM user_interests WHERE user_id=? AND category_id=l.category_id) THEN 4 ELSE 0 END + CASE WHEN u.faculty_id=? THEN 2 ELSE 0 END + CASE WHEN l.campus<>'' AND l.campus=? THEN 1 ELSE 0 END + CASE WHEN julianday(l.created_at)>=julianday('now','-7 days') THEN 1 ELSE 0 END)`
	queryArgs := []any{u.ID, u.ID, u.FacultyID, u.Campus}
	queryArgs = append(queryArgs, args...)
	order := "l.created_at DESC,l.id DESC"
	if f.Sort == "price_asc" {
		order = "CASE WHEN l.price_mode='negotiable' THEN 1 ELSE 0 END,l.price_minor ASC,l.id DESC"
	}
	if f.Sort == "price_desc" {
		order = "CASE WHEN l.price_mode='negotiable' THEN 1 ELSE 0 END,l.price_minor DESC,l.id DESC"
	}
	if f.Recommended && len(u.Interests) > 0 {
		order = "score DESC,l.created_at DESC,l.id DESC"
	}
	queryArgs = append(queryArgs, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := r.db.QueryContext(ctx, "SELECT "+listingColumns+",EXISTS(SELECT 1 FROM favorites WHERE user_id=? AND listing_id=l.id),"+score+" AS score"+from+" ORDER BY "+order+" LIMIT ? OFFSET ?", queryArgs...)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		l, e := scanListing(rows)
		if e != nil {
			rows.Close()
			return page, e
		}
		page.Items = append(page.Items, l)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	for i := range page.Items {
		page.Items[i].Photos, err = r.photos(ctx, page.Items[i].ID)
		if err != nil {
			return page, err
		}
	}
	return page, nil
}
func (r *Repository) SaveListing(ctx context.Context, authorID, id int64, in domain.ListingInput) (domain.Listing, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Listing{}, err
	}
	defer tx.Rollback()
	for i, key := range in.Photos {
		key = strings.TrimPrefix(key, "/api/media/")
		in.Photos[i] = key
		var n int
		if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM uploads WHERE key=? AND owner_id=?", key, authorID).Scan(&n); err != nil {
			return domain.Listing{}, err
		}
		if n != 1 {
			return domain.Listing{}, domain.ErrForbidden
		}
	}
	if id == 0 {
		res, e := tx.ExecContext(ctx, `INSERT INTO listings(author_id,kind,title,description,category_id,price_mode,price_minor,campus,status) VALUES(?,?,?,?,?,?,?,?,?)`, authorID, in.Kind, in.Title, in.Description, in.CategoryID, in.PriceMode, in.PriceMinor, in.Campus, in.Status)
		if e != nil {
			return domain.Listing{}, mapErr(e)
		}
		id, err = res.LastInsertId()
		if err != nil {
			return domain.Listing{}, err
		}
	} else {
		var owner int64
		if err = tx.QueryRowContext(ctx, "SELECT author_id FROM listings WHERE id=?", id).Scan(&owner); err != nil {
			return domain.Listing{}, mapErr(err)
		}
		if owner != authorID {
			return domain.Listing{}, domain.ErrForbidden
		}
		_, err = tx.ExecContext(ctx, `UPDATE listings SET kind=?,title=?,description=?,category_id=?,price_mode=?,price_minor=?,campus=?,status=?,updated_at=? WHERE id=?`, in.Kind, in.Title, in.Description, in.CategoryID, in.PriceMode, in.PriceMinor, in.Campus, in.Status, time.Now().UTC().Format(time.RFC3339Nano), id)
		if err != nil {
			return domain.Listing{}, mapErr(err)
		}
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM listing_photos WHERE listing_id=?", id); err != nil {
		return domain.Listing{}, err
	}
	for i, key := range in.Photos {
		if _, err = tx.ExecContext(ctx, "INSERT INTO listing_photos(listing_id,object_key,position) VALUES(?,?,?)", id, key, i); err != nil {
			return domain.Listing{}, mapErr(err)
		}
	}
	if err = tx.Commit(); err != nil {
		return domain.Listing{}, err
	}
	return r.Listing(ctx, id, authorID)
}
func (r *Repository) CloseListing(ctx context.Context, userID, id int64) error {
	l, err := r.Listing(ctx, id, userID)
	if err != nil {
		return err
	}
	if l.AuthorID != userID {
		return domain.ErrForbidden
	}
	_, err = r.db.ExecContext(ctx, "UPDATE listings SET status='closed',updated_at=? WHERE id=?", time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}
func (r *Repository) Favorite(ctx context.Context, userID, id int64, enabled bool) error {
	var err error
	if enabled {
		_, err = r.db.ExecContext(ctx, "INSERT OR IGNORE INTO favorites(user_id,listing_id) VALUES(?,?)", userID, id)
	} else {
		_, err = r.db.ExecContext(ctx, "DELETE FROM favorites WHERE user_id=? AND listing_id=?", userID, id)
	}
	return mapErr(err)
}
func (r *Repository) SaveUpload(ctx context.Context, u domain.Upload) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO uploads(key,owner_id,content_type,size) VALUES(?,?,?,?)", u.Key, u.OwnerID, u.ContentType, u.Size)
	return mapErr(err)
}
func (r *Repository) Upload(ctx context.Context, key string, userID int64) (domain.Upload, error) {
	var u domain.Upload
	err := r.db.QueryRowContext(ctx, `SELECT key,owner_id,content_type,size FROM uploads WHERE key=? AND (owner_id=? OR EXISTS(SELECT 1 FROM listing_photos WHERE object_key=uploads.key) OR EXISTS(SELECT 1 FROM users WHERE avatar_key=uploads.key))`, key, userID).Scan(&u.Key, &u.OwnerID, &u.ContentType, &u.Size)
	return u, mapErr(err)
}
func (r *Repository) Reviews(ctx context.Context, userID int64) ([]domain.Review, error) {
	items := []domain.Review{}
	rows, err := r.db.QueryContext(ctx, `SELECT r.id,r.conversation_id,r.author_id,u.name,r.recipient_id,r.rating,r.body,r.created_at FROM reviews r JOIN users u ON u.id=r.author_id WHERE r.recipient_id=? ORDER BY r.id DESC`, userID)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var v domain.Review
		if err = rows.Scan(&v.ID, &v.ConversationID, &v.AuthorID, &v.AuthorName, &v.RecipientID, &v.Rating, &v.Body, &v.CreatedAt); err != nil {
			return items, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}
