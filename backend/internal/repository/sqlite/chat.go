package sqlite

import (
	"context"
	"database/sql"
	"time"
	"uwuto/backend/internal/domain"
	"uwuto/backend/internal/service"
)

func (r *Repository) Conversations(ctx context.Context, userID int64) ([]domain.Conversation, error) {
	items := []domain.Conversation{}
	rows, err := r.db.QueryContext(ctx, `SELECT c.id,c.listing_id,l.title,u.id,u.name,COALESCE((SELECT body FROM messages WHERE conversation_id=c.id ORDER BY id DESC LIMIT 1),''),(SELECT COUNT(*) FROM messages WHERE conversation_id=c.id AND sender_id<>? AND read_at IS NULL),(SELECT COUNT(DISTINCT sender_id) FROM messages WHERE conversation_id=c.id)=2 AND NOT EXISTS(SELECT 1 FROM reviews WHERE conversation_id=c.id AND author_id=?),EXISTS(SELECT 1 FROM reviews WHERE conversation_id=c.id AND author_id=?) FROM conversations c JOIN listings l ON l.id=c.listing_id JOIN users u ON u.id=CASE WHEN c.initiator_id=? THEN c.owner_id ELSE c.initiator_id END WHERE c.initiator_id=? OR c.owner_id=? ORDER BY COALESCE((SELECT MAX(id) FROM messages WHERE conversation_id=c.id),0) DESC,c.id DESC`, userID, userID, userID, userID, userID, userID)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var v domain.Conversation
		if err = rows.Scan(&v.ID, &v.ListingID, &v.ListingTitle, &v.OtherUserID, &v.OtherUserName, &v.LastMessage, &v.UnreadCount, &v.CanReview, &v.Reviewed); err != nil {
			return items, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}
func (r *Repository) CreateConversation(ctx context.Context, userID, listingID int64) (domain.Conversation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Conversation{}, err
	}
	defer tx.Rollback()
	var ownerID int64
	var status string
	if err = tx.QueryRowContext(ctx, "SELECT author_id,status FROM listings WHERE id=?", listingID).Scan(&ownerID, &status); err != nil {
		return domain.Conversation{}, mapErr(err)
	}
	if ownerID == userID {
		return domain.Conversation{}, service.Invalid("нельзя написать самому себе")
	}
	if status != "active" {
		return domain.Conversation{}, service.Invalid("объявление закрыто")
	}
	if _, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO conversations(listing_id,initiator_id,owner_id) VALUES(?,?,?)", listingID, userID, ownerID); err != nil {
		return domain.Conversation{}, mapErr(err)
	}
	var id int64
	if err = tx.QueryRowContext(ctx, "SELECT id FROM conversations WHERE listing_id=? AND initiator_id=?", listingID, userID).Scan(&id); err != nil {
		return domain.Conversation{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.Conversation{}, err
	}
	all, err := r.Conversations(ctx, userID)
	for _, v := range all {
		if v.ID == id {
			return v, err
		}
	}
	return domain.Conversation{}, domain.ErrNotFound
}
func conversationParticipant(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, conversationID, userID int64) (int64, error) {
	var initiator, owner int64
	err := q.QueryRowContext(ctx, "SELECT initiator_id,owner_id FROM conversations WHERE id=?", conversationID).Scan(&initiator, &owner)
	if err != nil {
		return 0, mapErr(err)
	}
	if userID != initiator && userID != owner {
		return 0, domain.ErrForbidden
	}
	if userID == owner {
		return initiator, nil
	}
	return owner, nil
}
func (r *Repository) Messages(ctx context.Context, userID, conversationID int64) ([]domain.Message, error) {
	items := []domain.Message{}
	if _, err := conversationParticipant(ctx, r.db, conversationID, userID); err != nil {
		return items, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id,conversation_id,sender_id,body,created_at,read_at FROM messages WHERE id IN (SELECT id FROM messages WHERE conversation_id=? ORDER BY id DESC LIMIT 200) ORDER BY id`, conversationID)
	if err != nil {
		return items, err
	}
	for rows.Next() {
		var v domain.Message
		if err = rows.Scan(&v.ID, &v.ConversationID, &v.SenderID, &v.Body, &v.CreatedAt, &v.ReadAt); err != nil {
			rows.Close()
			return items, err
		}
		items = append(items, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return items, err
	}
	return items, nil
}
func (r *Repository) SendMessage(ctx context.Context, userID, conversationID int64, body string) (domain.Message, error) {
	if _, err := conversationParticipant(ctx, r.db, conversationID, userID); err != nil {
		return domain.Message{}, err
	}
	res, err := r.db.ExecContext(ctx, "INSERT INTO messages(conversation_id,sender_id,body) VALUES(?,?,?)", conversationID, userID, body)
	if err != nil {
		return domain.Message{}, mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Message{}, err
	}
	var v domain.Message
	err = r.db.QueryRowContext(ctx, "SELECT id,conversation_id,sender_id,body,created_at,read_at FROM messages WHERE id=?", id).Scan(&v.ID, &v.ConversationID, &v.SenderID, &v.Body, &v.CreatedAt, &v.ReadAt)
	return v, err
}
func (r *Repository) CreateReview(ctx context.Context, userID, conversationID int64, rating int, body string) (domain.Review, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Review{}, err
	}
	defer tx.Rollback()
	recipient, err := conversationParticipant(ctx, tx, conversationID, userID)
	if err != nil {
		return domain.Review{}, err
	}
	var count int
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(DISTINCT sender_id) FROM messages WHERE conversation_id=?", conversationID).Scan(&count); err != nil {
		return domain.Review{}, err
	}
	if count != 2 {
		return domain.Review{}, service.Invalid("сначала обменяйтесь сообщениями с другим студентом")
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO reviews(conversation_id,author_id,recipient_id,rating,body) VALUES(?,?,?,?,?)", conversationID, userID, recipient, rating, body)
	if err != nil {
		return domain.Review{}, mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Review{}, err
	}
	var v domain.Review
	err = tx.QueryRowContext(ctx, `SELECT r.id,r.conversation_id,r.author_id,u.name,r.recipient_id,r.rating,r.body,r.created_at FROM reviews r JOIN users u ON u.id=r.author_id WHERE r.id=?`, id).Scan(&v.ID, &v.ConversationID, &v.AuthorID, &v.AuthorName, &v.RecipientID, &v.Rating, &v.Body, &v.CreatedAt)
	if err != nil {
		return v, err
	}
	return v, tx.Commit()
}

func (r *Repository) ConversationPeer(ctx context.Context, userID, conversationID int64) (int64, error) {
	return conversationParticipant(ctx, r.db, conversationID, userID)
}
func (r *Repository) ReadMessagesThrough(ctx context.Context, userID, conversationID, throughID int64) (domain.ReadReceipt, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ReadReceipt{}, err
	}
	defer tx.Rollback()
	if _, err = conversationParticipant(ctx, tx, conversationID, userID); err != nil {
		return domain.ReadReceipt{}, err
	}
	var count int
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM messages WHERE conversation_id=? AND id=?", conversationID, throughID).Scan(&count); err != nil {
		return domain.ReadReceipt{}, err
	}
	if count != 1 {
		return domain.ReadReceipt{}, service.Invalid("сообщение не найдено в этом диалоге")
	}
	receipt := domain.ReadReceipt{ConversationID: conversationID, ReaderID: userID, ThroughID: throughID, ReadAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if _, err = tx.ExecContext(ctx, "UPDATE messages SET read_at=? WHERE conversation_id=? AND sender_id<>? AND id<=? AND read_at IS NULL", receipt.ReadAt, conversationID, userID, throughID); err != nil {
		return domain.ReadReceipt{}, err
	}
	return receipt, tx.Commit()
}
