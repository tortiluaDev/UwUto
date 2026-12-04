package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"uwuto/backend/internal/httpapi"
	"uwuto/backend/internal/repository/sqlite"
	"uwuto/backend/internal/service"
)

func setup(t *testing.T) (*http.Client, string, *service.Service) {
	t.Helper()
	return setupWithVerification(t, true)
}
func setupWithVerification(t *testing.T, required bool) (*http.Client, string, *service.Service) {
	t.Helper()
	repo, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { repo.Close() })
	svc := service.New(repo, nil)
	handler := httpapi.New(svc, httpapi.Config{RequireStudentVerification: required})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Cleanup(handler.Close)
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}, server.URL, svc
}
func request(t *testing.T, c *http.Client, base, method, path, body string, want int) map[string]any {
	t.Helper()
	req, _ := http.NewRequest(method, base+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var v map[string]any
	json.NewDecoder(res.Body).Decode(&v)
	if res.StatusCode != want {
		t.Fatalf("%s %s got %d want %d: %+v", method, path, res.StatusCode, want, v)
	}
	return v
}
func TestRegistrationSessionAndVerificationGate(t *testing.T) {
	c, base, _ := setup(t)
	request(t, c, base, "POST", "/api/auth/register", `{"email":"student@example.test","password":"safe-password-123","name":"Анна","faculty_id":1,"student_group":"ВИ-21"}`, 201)
	me := request(t, c, base, "GET", "/api/me", "", 200)
	if me["verified"] != false || me["verification_status"] != "pending" {
		t.Fatalf("unexpected profile: %+v", me)
	}
	request(t, c, base, "GET", "/api/listings", "", 403)
	request(t, c, base, "POST", "/api/auth/logout", "{}", 204)
	request(t, c, base, "GET", "/api/me", "", 401)
	request(t, c, base, "POST", "/api/auth/login", `{"email":"STUDENT@example.test","password":"safe-password-123"}`, 200)
	request(t, c, base, "GET", "/api/me", "", 200)
}

func TestVerifiedStudentCanPublishFilterAndFavorite(t *testing.T) {
	c, base, svc := setup(t)
	if err := svc.BootstrapAdmin(t.Context(), "admin@example.test", "safe-password-123", "Администратор"); err != nil {
		t.Fatal(err)
	}
	request(t, c, base, "POST", "/api/auth/register", `{"email":"author@example.test","password":"safe-password-123","name":"Автор","faculty_id":1}`, 201)
	request(t, c, base, "POST", "/api/auth/logout", "{}", 204)
	request(t, c, base, "POST", "/api/auth/login", `{"email":"admin@example.test","password":"safe-password-123"}`, 200)
	request(t, c, base, "POST", "/api/admin/verifications/1", `{"approve":true}`, 200)
	request(t, c, base, "POST", "/api/auth/logout", "{}", 204)
	request(t, c, base, "POST", "/api/auth/login", `{"email":"author@example.test","password":"safe-password-123"}`, 200)
	l := request(t, c, base, "POST", "/api/listings", `{"kind":"offer","title":"Сделаю макет сайта","description":"Помогу с дизайном учебного проекта","category_id":2,"price_mode":"free","price_minor":0,"campus":"Главный корпус","photos":[]}`, 201)
	if l["id"] != float64(1) {
		t.Fatalf("unexpected listing: %+v", l)
	}
	page := request(t, c, base, "GET", "/api/listings?q=макет&price_mode=free", "", 200)
	if page["total"] != float64(1) {
		t.Fatalf("missing listing: %+v", page)
	}
	request(t, c, base, "PUT", "/api/listings/1/favorite", "{}", 204)
	request(t, c, base, "PATCH", "/api/listings/1", `{"status":"closed"}`, 200)
	page = request(t, c, base, "GET", "/api/listings", "", 200)
	if page["total"] != float64(0) {
		t.Fatalf("closed listing in feed: %+v", page)
	}
}

func verifiedClient(t *testing.T, svc *service.Service, base, email, name string) *http.Client {
	t.Helper()
	if err := svc.BootstrapAdmin(t.Context(), email, "safe-password-123", name); err != nil {
		t.Fatal(err)
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	request(t, c, base, "POST", "/api/auth/login", `{"email":"`+email+`","password":"safe-password-123"}`, 200)
	return c
}
func TestChatPrivacyAndReviewsRequireMutualContact(t *testing.T) {
	_, base, svc := setup(t)
	a := verifiedClient(t, svc, base, "a@example.test", "Автор")
	b := verifiedClient(t, svc, base, "b@example.test", "Заказчик")
	outsider := verifiedClient(t, svc, base, "c@example.test", "Другой")
	request(t, a, base, "POST", "/api/listings", `{"kind":"offer","title":"Разработка сайта","description":"Сделаю учебный сайт для портфолио","category_id":1,"price_mode":"free","photos":[]}`, 201)
	request(t, a, base, "POST", "/api/conversations", `{"listing_id":1}`, 400)
	request(t, b, base, "POST", "/api/conversations", `{"listing_id":1}`, 201)
	request(t, outsider, base, "GET", "/api/conversations/1/messages", "", 403)
	request(t, outsider, base, "POST", "/api/conversations/1/messages", `{"body":"чужое сообщение"}`, 403)
	request(t, b, base, "POST", "/api/conversations/1/reviews", `{"rating":5,"body":"Хорошая работа"}`, 400)
	request(t, b, base, "POST", "/api/conversations/1/messages", `{"body":"Привет, обсудим сайт?"}`, 201)
	request(t, a, base, "POST", "/api/conversations/1/messages", `{"body":"Да, встретимся в вузе"}`, 201)
	request(t, b, base, "POST", "/api/conversations/1/reviews", `{"rating":5,"body":"Хорошая работа"}`, 201)
	request(t, b, base, "POST", "/api/conversations/1/reviews", `{"rating":1,"body":"Повтор"}`, 409)
	u := request(t, b, base, "GET", "/api/users/1", "", 200)
	if u["rating"] != float64(5) || u["review_count"] != float64(1) {
		t.Fatalf("unexpected rating: %+v", u)
	}
}

func TestRecommendationsUseAgreedWeightsAndExcludeOwn(t *testing.T) {
	_, base, svc := setup(t)
	a := verifiedClient(t, svc, base, "author@example.test", "Автор")
	viewer := verifiedClient(t, svc, base, "viewer@example.test", "Студент")
	request(t, viewer, base, "PATCH", "/api/me", `{"name":"Студент","faculty_id":1,"student_group":"","bio":"","campus":"Главный корпус","interests":[2]}`, 200)
	request(t, a, base, "POST", "/api/listings", `{"kind":"offer","title":"Макет для портфолио","description":"Разработаю дизайн небольшого сайта","category_id":2,"price_mode":"free","campus":"Главный корпус","photos":[]}`, 201)
	request(t, a, base, "POST", "/api/listings", `{"kind":"offer","title":"Помогу с программой","description":"Объясню основы Go на примерах","category_id":1,"price_mode":"free","campus":"Главный корпус","photos":[]}`, 201)
	request(t, viewer, base, "POST", "/api/listings", `{"kind":"offer","title":"Моё объявление","description":"Проверка исключения своих объявлений","category_id":2,"price_mode":"free","photos":[]}`, 201)
	res, err := viewer.Get(base + "/api/recommendations")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var v []map[string]any
	if err = json.NewDecoder(res.Body).Decode(&v); err != nil {
		t.Fatal(err)
	}
	if len(v) != 2 || v[0]["id"] != float64(1) || v[0]["score"] != float64(8) || v[1]["score"] != float64(4) {
		t.Fatalf("unexpected recommendations: %+v", v)
	}
}
