package httpapi_test

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"
	"unicode/utf8"
	"uwuto/backend/internal/httpapi"
	"uwuto/backend/internal/repository/sqlite"
	"uwuto/backend/internal/service"
)

func TestDemoRefreshIsIdempotentAndPreservesExistingAccounts(t *testing.T) {
	repo, err := sqlite.Open(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	handler := httpapi.New(service.New(repo, nil), httpapi.Config{})
	server := httptest.NewServer(handler)
	defer server.Close()
	defer handler.Close()
	client := func() *http.Client { jar, _ := cookiejar.New(nil); return &http.Client{Jar: jar} }
	real, demonstration := client(), client()
	request(t, real, server.URL, "POST", "/api/auth/register", `{"email":"real@example.test","password":"real-password-123","name":"Настоящий студент","faculty_id":4,"student_group":"Р-11"}`, 201)
	original := request(t, real, server.URL, "PATCH", "/api/me", `{"bio":"Этот профиль не относится к демонстрации.","campus":"Мой корпус","interests":[7]}`, 200)
	request(t, demonstration, server.URL, "POST", "/api/auth/register", `{"email":"anya@demo.uwuto.local","password":"custom-demo-password","name":"Старое имя","faculty_id":1}`, 201)
	if err = repo.SeedDemo(t.Context()); err != nil {
		t.Fatal(err)
	}
	page := request(t, real, server.URL, "GET", "/api/listings", "", 200)
	if page["total"] != float64(18) {
		t.Fatalf("want 18 distinct demo listings, got %+v", page["total"])
	}
	accounts := []string{"anya", "maks", "dasha", "ilya", "sonya", "nikita", "alina", "kirill", "lena"}
	for _, alias := range accounts {
		password := "UwutoDemo123!"
		if alias == "anya" {
			password = "custom-demo-password"
		}
		profile := request(t, demonstration, server.URL, "POST", "/api/auth/login", `{"email":"`+alias+`@demo.uwuto.local","password":"`+password+`"}`, 200)
		if utf8.RuneCountInString(profile["bio"].(string)) < 200 || len(profile["interests"].([]any)) < 2 {
			t.Fatalf("demo profile needs a detailed bio and interests: %s", alias)
		}
		if alias == "anya" && (profile["verified"] != false || profile["verification_status"] != "pending") {
			t.Fatalf("seed replaced existing verification: %+v", profile)
		}
	}
	request(t, demonstration, server.URL, "POST", "/api/auth/login", `{"email":"anya@demo.uwuto.local","password":"custom-demo-password"}`, 200)
	request(t, demonstration, server.URL, "PATCH", "/api/listings/1", `{"status":"closed","description":"Описание изменено владельцем, seed не должен его перезаписывать."}`, 200)
	if err = repo.SeedDemo(t.Context()); err != nil {
		t.Fatal(err)
	}
	current := request(t, real, server.URL, "GET", "/api/me", "", 200)
	if !reflect.DeepEqual(current, original) {
		t.Fatalf("non-demo profile changed: before=%+v after=%+v", original, current)
	}
	listing := request(t, real, server.URL, "GET", "/api/listings/1", "", 200)
	if listing["status"] != "closed" || listing["description"] != "Описание изменено владельцем, seed не должен его перезаписывать." {
		t.Fatalf("existing listing overwritten: %+v", listing)
	}
	page = request(t, real, server.URL, "GET", "/api/listings", "", 200)
	if page["total"] != float64(17) {
		t.Fatalf("repeat seed duplicated or reopened listings: %+v", page["total"])
	}
}
