package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"

	"realworld-backend/articles"
	"realworld-backend/common"
	"realworld-backend/users"
)

var test_db *gorm.DB
var router *gin.Engine

// Setup test environment
func setupIntegrationTest() {
	gin.SetMode(gin.TestMode)

	// Initialize test database
	test_db = common.TestDBInit()

	// Run migrations
	users.AutoMigrate()
	test_db.AutoMigrate(&articles.ArticleModel{})
	test_db.AutoMigrate(&articles.TagModel{})
	test_db.AutoMigrate(&articles.FavoriteModel{})
	test_db.AutoMigrate(&articles.ArticleUserModel{})
	test_db.AutoMigrate(&articles.CommentModel{})

	// Setup router
	router = gin.Default()
	v1 := router.Group("/api")

	users.UsersRegister(v1.Group("/users"))
	v1.Use(users.AuthMiddleware(false))
	articles.ArticlesAnonymousRegister(v1.Group("/articles"))
	articles.TagsAnonymousRegister(v1.Group("/tags"))

	v1.Use(users.AuthMiddleware(true))
	users.UserRegister(v1.Group("/user"))
	users.ProfileRegister(v1.Group("/profiles"))
	articles.ArticlesRegister(v1.Group("/articles"))
}

func teardownIntegrationTest() {
	common.TestDBFree(test_db)
}

// =============================================================================
// TASK 2.1: AUTHENTICATION INTEGRATION TESTS
// =============================================================================

// Test 1: User Registration with valid data
func TestIntegrationUserRegistration(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	payload := map[string]interface{}{
		"user": map[string]string{
			"username": "testuser1",
			"email":    "testuser1@example.com",
			"password": "password123",
		},
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Registration should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	asserts.Contains(response, "user", "Response should contain user object")
	user := response["user"].(map[string]interface{})
	asserts.Contains(user, "token", "User should have token")
	asserts.Equal("testuser1", user["username"])
	asserts.Equal("testuser1@example.com", user["email"])
}

// Test 2: User Registration with invalid data (missing fields)
func TestIntegrationUserRegistrationInvalid(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	payload := map[string]interface{}{
		"user": map[string]string{
			"username": "test",
			"email":    "invalid-email", // Invalid email
			"password": "123",           // Password too short
		},
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusUnprocessableEntity, w.Code, "Invalid registration should return 422")
}

// Test 3: User Login with valid credentials
func TestIntegrationUserLogin(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	// First, register a user
	regPayload := map[string]interface{}{
		"user": map[string]string{
			"username": "logintest",
			"email":    "logintest@example.com",
			"password": "password123",
		},
	}
	jsonData, _ := json.Marshal(regPayload)
	regReq, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
	regReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(httptest.NewRecorder(), regReq)

	// Now, login
	loginPayload := map[string]interface{}{
		"user": map[string]string{
			"email":    "logintest@example.com",
			"password": "password123",
		},
	}

	jsonData, _ = json.Marshal(loginPayload)
	req, _ := http.NewRequest("POST", "/api/users/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Login should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	asserts.Contains(response, "user", "Response should contain user object")
	user := response["user"].(map[string]interface{})
	asserts.Contains(user, "token", "User should have token")
}

// Test 4: User Login with invalid credentials
func TestIntegrationUserLoginInvalid(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	loginPayload := map[string]interface{}{
		"user": map[string]string{
			"email":    "nonexistent@example.com",
			"password": "wrongpassword",
		},
	}

	jsonData, _ := json.Marshal(loginPayload)
	req, _ := http.NewRequest("POST", "/api/users/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusForbidden, w.Code, "Invalid login should return 403")
}

// Test 5: Get current user with valid token
func TestIntegrationGetCurrentUser(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	// Register and get token
	regPayload := map[string]interface{}{
		"user": map[string]string{
			"username": "currentuser",
			"email":    "currentuser@example.com",
			"password": "password123",
		},
	}
	jsonData, _ := json.Marshal(regPayload)
	regReq, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
	regReq.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, regReq)

	var regResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &regResponse)
	token := regResponse["user"].(map[string]interface{})["token"].(string)

	// Get current user
	req, _ := http.NewRequest("GET", "/api/user", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Get current user should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	user := response["user"].(map[string]interface{})
	asserts.Equal("currentuser", user["username"])
}

// Test 6: Get current user with invalid/missing token
func TestIntegrationGetCurrentUserNoToken(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	req, _ := http.NewRequest("GET", "/api/user", nil)
	// No Authorization header

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusUnauthorized, w.Code, "Request without token should return 401")
}

// =============================================================================
// TASK 2.2: ARTICLE CRUD INTEGRATION TESTS
// =============================================================================

// Test 7: Create article with authentication
func TestIntegrationCreateArticle(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	// Register and get token
	token := registerUserAndGetToken("articleauthor", "author@example.com", "password123")

	// Create article
	articlePayload := map[string]interface{}{
		"article": map[string]interface{}{
			"title":       "Test Article",
			"description": "Test Description",
			"body":        "Test Body",
			"tagList":     []string{"test", "go"},
		},
	}

	jsonData, _ := json.Marshal(articlePayload)
	req, _ := http.NewRequest("POST", "/api/articles", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Create article should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	article := response["article"].(map[string]interface{})
	asserts.Equal("Test Article", article["title"])
	asserts.Contains(article, "slug")
}

// Test 8: Create article without authentication
func TestIntegrationCreateArticleNoAuth(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	articlePayload := map[string]interface{}{
		"article": map[string]interface{}{
			"title":       "Unauthorized Article",
			"description": "Test",
			"body":        "Test",
		},
	}

	jsonData, _ := json.Marshal(articlePayload)
	req, _ := http.NewRequest("POST", "/api/articles", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusUnauthorized, w.Code, "Create article without auth should return 401")
}

// Test 9: List articles
func TestIntegrationListArticles(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	// Create some articles first
	token := registerUserAndGetToken("listuser", "list@example.com", "password123")
	createTestArticle(token, "Article 1", "Desc 1", "Body 1", []string{"tag1"})
	createTestArticle(token, "Article 2", "Desc 2", "Body 2", []string{"tag2"})

	// List articles
	req, _ := http.NewRequest("GET", "/api/articles", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "List articles should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	articles := response["articles"].([]interface{})
	asserts.GreaterOrEqual(len(articles), 2, "Should have at least 2 articles")
}

// Test 10: Get single article
func TestIntegrationGetSingleArticle(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("getuser", "get@example.com", "password123")
	slug := createTestArticle(token, "Single Article", "Description", "Body", []string{"test"})

	// Get the article
	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/articles/%s", slug), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Get article should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	article := response["article"].(map[string]interface{})
	asserts.Equal("Single Article", article["title"])
}

// Test 11: Update article as author
func TestIntegrationUpdateArticle(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("updateuser", "update@example.com", "password123")
	slug := createTestArticle(token, "Original Title", "Original Desc", "Original Body", []string{"test"})

	// Update the article
	updatePayload := map[string]interface{}{
		"article": map[string]interface{}{
			"title":       "Updated Title",
			"description": "Updated Description",
		},
	}

	jsonData, _ := json.Marshal(updatePayload)
	req, _ := http.NewRequest("PUT", fmt.Sprintf("/api/articles/%s", slug), bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Update article should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	article := response["article"].(map[string]interface{})
	asserts.Equal("Updated Title", article["title"])
	asserts.Equal("Updated Description", article["description"])
}

// Test 12: Update article as non-author (should fail)
func TestIntegrationUpdateArticleNonAuthor(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	// Create article with user1
	token1 := registerUserAndGetToken("author1", "author1@example.com", "password123")
	slug := createTestArticle(token1, "Article", "Desc", "Body", []string{"test"})

	// Try to update with user2
	token2 := registerUserAndGetToken("author2", "author2@example.com", "password123")

	updatePayload := map[string]interface{}{
		"article": map[string]interface{}{
			"title": "Hacked Title",
		},
	}

	jsonData, _ := json.Marshal(updatePayload)
	req, _ := http.NewRequest("PUT", fmt.Sprintf("/api/articles/%s", slug), bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token2))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusForbidden, w.Code, "Non-author update should return 403")
}

// Test 13: Delete article as author
func TestIntegrationDeleteArticle(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("deleteuser", "delete@example.com", "password123")
	slug := createTestArticle(token, "Article to Delete", "Desc", "Body", []string{"test"})

	// Delete the article
	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/articles/%s", slug), nil)
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Delete article should return 200")

	// Verify article is deleted
	getReq, _ := http.NewRequest("GET", fmt.Sprintf("/api/articles/%s", slug), nil)
	getW := httptest.NewRecorder()
	router.ServeHTTP(getW, getReq)

	asserts.Equal(http.StatusNotFound, getW.Code, "Deleted article should return 404")
}

// Test 14: Delete article as non-author (should fail)
func TestIntegrationDeleteArticleNonAuthor(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	// Create article with user1
	token1 := registerUserAndGetToken("delauthor1", "delauthor1@example.com", "password123")
	slug := createTestArticle(token1, "Protected Article", "Desc", "Body", []string{"test"})

	// Try to delete with user2
	token2 := registerUserAndGetToken("delauthor2", "delauthor2@example.com", "password123")

	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/articles/%s", slug), nil)
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token2))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusForbidden, w.Code, "Non-author delete should return 403")
}

// =============================================================================
// TASK 2.3: ARTICLE INTERACTION INTEGRATION TESTS
// =============================================================================

// Test 15: Favorite an article
func TestIntegrationFavoriteArticle(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("favuser", "fav@example.com", "password123")
	slug := createTestArticle(token, "Favorite Article", "Desc", "Body", []string{"test"})

	// Favorite the article
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/articles/%s/favorite", slug), nil)
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Favorite article should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	article := response["article"].(map[string]interface{})
	asserts.True(article["favorited"].(bool), "Article should be favorited")
	asserts.Equal(float64(1), article["favoritesCount"], "Favorites count should be 1")
}

// Test 16: Unfavorite an article
func TestIntegrationUnfavoriteArticle(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("unfavuser", "unfav@example.com", "password123")
	slug := createTestArticle(token, "Unfavorite Article", "Desc", "Body", []string{"test"})

	// Favorite first
	favReq, _ := http.NewRequest("POST", fmt.Sprintf("/api/articles/%s/favorite", slug), nil)
	favReq.Header.Set("Authorization", fmt.Sprintf("Token %s", token))
	router.ServeHTTP(httptest.NewRecorder(), favReq)

	// Unfavorite
	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/articles/%s/favorite", slug), nil)
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Unfavorite article should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	article := response["article"].(map[string]interface{})
	asserts.False(article["favorited"].(bool), "Article should not be favorited")
	asserts.Equal(float64(0), article["favoritesCount"], "Favorites count should be 0")
}

// Test 17: Create comment on article
func TestIntegrationCreateComment(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("commentuser", "comment@example.com", "password123")
	slug := createTestArticle(token, "Comment Article", "Desc", "Body", []string{"test"})

	// Create comment
	commentPayload := map[string]interface{}{
		"comment": map[string]string{
			"body": "This is a test comment",
		},
	}

	jsonData, _ := json.Marshal(commentPayload)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/articles/%s/comments", slug), bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Create comment should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	comment := response["comment"].(map[string]interface{})
	asserts.Equal("This is a test comment", comment["body"])
}

// Test 18: List comments on article
func TestIntegrationListComments(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("listcommentsuser", "listcom@example.com", "password123")
	slug := createTestArticle(token, "Comments List Article", "Desc", "Body", []string{"test"})

	// Create multiple comments
	createTestComment(token, slug, "Comment 1")
	createTestComment(token, slug, "Comment 2")

	// List comments
	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/articles/%s/comments", slug), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "List comments should return 200")

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	comments := response["comments"].([]interface{})
	asserts.GreaterOrEqual(len(comments), 2, "Should have at least 2 comments")
}

// Test 19: Delete comment as author
func TestIntegrationDeleteComment(t *testing.T) {
	setupIntegrationTest()
	defer teardownIntegrationTest()

	asserts := assert.New(t)

	token := registerUserAndGetToken("delcommentuser", "delcom@example.com", "password123")
	slug := createTestArticle(token, "Delete Comment Article", "Desc", "Body", []string{"test"})

	// Create comment and get its ID
	commentID := createTestComment(token, slug, "Comment to delete")

	// Delete the comment
	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/articles/%s/comments/%d", slug, commentID), nil)
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	asserts.Equal(http.StatusOK, w.Code, "Delete comment should return 200")
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

func registerUserAndGetToken(username, email, password string) string {
	payload := map[string]interface{}{
		"user": map[string]string{
			"username": username,
			"email":    email,
			"password": password,
		},
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	user := response["user"].(map[string]interface{})

	return user["token"].(string)
}

func createTestArticle(token, title, description, body string, tags []string) string {
	articlePayload := map[string]interface{}{
		"article": map[string]interface{}{
			"title":       title,
			"description": description,
			"body":        body,
			"tagList":     tags,
		},
	}

	jsonData, _ := json.Marshal(articlePayload)
	req, _ := http.NewRequest("POST", "/api/articles", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	article := response["article"].(map[string]interface{})

	return article["slug"].(string)
}

func createTestComment(token, slug, body string) int {
	commentPayload := map[string]interface{}{
		"comment": map[string]string{
			"body": body,
		},
	}

	jsonData, _ := json.Marshal(commentPayload)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/articles/%s/comments", slug), bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", token))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	comment := response["comment"].(map[string]interface{})

	return int(comment["id"].(float64))
}

// Test main
func TestMain(m *testing.M) {
	exitVal := m.Run()
	os.Exit(exitVal)
}
