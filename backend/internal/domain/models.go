package domain

import "errors"

var (
	ErrUnavailable  = errors.New("хранилище фотографий временно недоступно")
	ErrNotFound     = errors.New("не найдено")
	ErrForbidden    = errors.New("доступ запрещён")
	ErrUnauthorized = errors.New("войдите в аккаунт")
	ErrConflict     = errors.New("запись уже существует")
	ErrInvalid      = errors.New("проверьте введённые данные")
)

type Named struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
type Meta struct {
	VerificationRequired bool    `json:"verification_required"`
	Faculties            []Named `json:"faculties"`
	Categories           []Named `json:"categories"`
}
type User struct {
	VerificationRequired bool    `json:"verification_required"`
	ID                   int64   `json:"id"`
	Email                string  `json:"email,omitempty"`
	Name                 string  `json:"name"`
	FacultyID            int64   `json:"faculty_id"`
	StudentGroup         string  `json:"student_group"`
	Bio                  string  `json:"bio"`
	Campus               string  `json:"campus"`
	AvatarKey            string  `json:"avatar_key"`
	AvatarURL            string  `json:"avatar_url"`
	Role                 string  `json:"role"`
	Verified             bool    `json:"verified"`
	Interests            []int64 `json:"interests"`
	Rating               float64 `json:"rating"`
	ReviewCount          int64   `json:"review_count"`
	VerificationStatus   string  `json:"verification_status"`
	VerificationReason   string  `json:"verification_reason"`
}
type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type RegisterInput struct {
	Credentials
	Name         string `json:"name"`
	FacultyID    int64  `json:"faculty_id"`
	StudentGroup string `json:"student_group"`
}
type ProfileInput struct {
	Name         string  `json:"name"`
	FacultyID    int64   `json:"faculty_id"`
	StudentGroup string  `json:"student_group"`
	Bio          string  `json:"bio"`
	Campus       string  `json:"campus"`
	AvatarKey    string  `json:"avatar_key"`
	Interests    []int64 `json:"interests"`
}
type ListingInput struct {
	Kind        string   `json:"kind"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CategoryID  int64    `json:"category_id"`
	PriceMode   string   `json:"price_mode"`
	PriceMinor  int64    `json:"price_minor"`
	Campus      string   `json:"campus"`
	Status      string   `json:"status"`
	Photos      []string `json:"photos"`
}
type Listing struct {
	ID              int64  `json:"id"`
	AuthorID        int64  `json:"author_id"`
	AuthorName      string `json:"author_name"`
	AuthorFacultyID int64  `json:"author_faculty_id"`
	ListingInput
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Favorite  bool   `json:"favorite"`
	Score     int    `json:"score"`
}
type ListingFilter struct {
	Q, Kind, PriceMode, Campus, Sort string
	CategoryID, FacultyID, AuthorID  int64
	Page, PageSize                   int
	Favorites, Recommended           bool
	MinPrice, MaxPrice               *int64
}
type ListingPage struct {
	Items    []Listing `json:"items"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}
type Verification struct {
	ID           int64  `json:"id"`
	UserID       int64  `json:"user_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	FacultyID    int64  `json:"faculty_id"`
	StudentGroup string `json:"student_group"`
	Status       string `json:"status"`
	Reason       string `json:"reason"`
	CreatedAt    string `json:"created_at"`
}
type Conversation struct {
	ID            int64  `json:"id"`
	ListingID     int64  `json:"listing_id"`
	ListingTitle  string `json:"listing_title"`
	OtherUserID   int64  `json:"other_user_id"`
	OtherUserName string `json:"other_user_name"`
	LastMessage   string `json:"last_message"`
	UnreadCount   int    `json:"unread_count"`
	CanReview     bool   `json:"can_review"`
	Reviewed      bool   `json:"reviewed"`
}
type Message struct {
	ID             int64   `json:"id"`
	ConversationID int64   `json:"conversation_id"`
	SenderID       int64   `json:"sender_id"`
	Body           string  `json:"body"`
	CreatedAt      string  `json:"created_at"`
	ReadAt         *string `json:"read_at"`
}
type Review struct {
	ID             int64  `json:"id"`
	ConversationID int64  `json:"conversation_id"`
	AuthorID       int64  `json:"author_id"`
	AuthorName     string `json:"author_name"`
	RecipientID    int64  `json:"recipient_id"`
	Rating         int    `json:"rating"`
	Body           string `json:"body"`
	CreatedAt      string `json:"created_at"`
}
type Upload struct {
	Key         string `json:"key"`
	URL         string `json:"url"`
	OwnerID     int64  `json:"-"`
	ContentType string `json:"-"`
	Size        int64  `json:"-"`
}

// ReadReceipt is an explicit acknowledgement of the messages actually displayed.
type ReadReceipt struct {
	ConversationID int64  `json:"conversation_id"`
	ReaderID       int64  `json:"reader_id"`
	ThroughID      int64  `json:"through_id"`
	ReadAt         string `json:"read_at"`
}
