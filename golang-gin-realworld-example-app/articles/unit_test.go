package articles

import (
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"
	"realworld-backend/common"
	"realworld-backend/users"
)

var test_db *gorm.DB

// Test helper functions

func setupTestDB() {
	test_db = common.TestDBInit()
	users.AutoMigrate()
	test_db.AutoMigrate(&ArticleModel{})
	test_db.AutoMigrate(&TagModel{})
	test_db.AutoMigrate(&FavoriteModel{})
	test_db.AutoMigrate(&ArticleUserModel{})
	test_db.AutoMigrate(&CommentModel{})
}

func teardownTestDB() {
	common.TestDBFree(test_db)
}

func createTestUser(username, email string) users.UserModel {
	userModel := users.UserModel{
		Username: username,
		Email:    email,
		Bio:      "Test bio",
	}
	// Use the password hash directly for testing
	userModel.PasswordHash = "$2a$10$test"
	test_db.Create(&userModel)
	return userModel
}

func createTestArticle(title, description, body string, author ArticleUserModel) ArticleModel {
	article := ArticleModel{
		Title:       title,
		Slug:        fmt.Sprintf("%s-slug", strings.ToLower(strings.ReplaceAll(title, " ", "-"))),
		Description: description,
		Body:        body,
		Author:      author,
		AuthorID:    author.ID,
	}
	test_db.Create(&article)
	return article
}

// =============================================================================
// MODEL TESTS
// =============================================================================

// Test 1: Test ArticleModel creation with valid data
func TestArticleModelCreation(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser1", "test1@example.com")
	articleUser := GetArticleUserModel(user)

	article := ArticleModel{
		Title:       "Test Article",
		Slug:        "test-article",
		Description: "Test description",
		Body:        "Test body content",
		Author:      articleUser,
		AuthorID:    articleUser.ID,
	}

	err := test_db.Create(&article).Error
	asserts.NoError(err, "Article should be created successfully")
	asserts.NotZero(article.ID, "Article ID should be set")
	asserts.Equal("Test Article", article.Title)
	asserts.Equal("test-article", article.Slug)
}

// Test 2: Test GetArticleUserModel function
func TestGetArticleUserModel(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser2", "test2@example.com")

	articleUser := GetArticleUserModel(user)
	asserts.NotZero(articleUser.ID, "ArticleUserModel should be created")
	asserts.Equal(user.ID, articleUser.UserModelID)

	// Test with zero ID user
	emptyUser := users.UserModel{ID: 0}
	emptyArticleUser := GetArticleUserModel(emptyUser)
	asserts.Zero(emptyArticleUser.ID, "Should return empty ArticleUserModel for user with ID 0")
}

// Test 3: Test Article favorite functionality
func TestArticleFavorite(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser3", "test3@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Favorite Test", "Description", "Body", articleUser)

	// Test favorite count initially
	count := article.favoritesCount()
	asserts.Equal(uint(0), count, "Initial favorites count should be 0")

	// Test isFavoriteBy before favoriting
	isFav := article.isFavoriteBy(articleUser)
	asserts.False(isFav, "Article should not be favorited initially")

	// Test favoriting
	err := article.favoriteBy(articleUser)
	asserts.NoError(err, "Article should be favorited successfully")

	// Refresh article from DB
	var refreshedArticle ArticleModel
	test_db.First(&refreshedArticle, article.ID)

	count = refreshedArticle.favoritesCount()
	asserts.Equal(uint(1), count, "Favorites count should be 1 after favoriting")

	isFav = refreshedArticle.isFavoriteBy(articleUser)
	asserts.True(isFav, "Article should be favorited")
}

// Test 4: Test Article unfavorite functionality
func TestArticleUnfavorite(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser4", "test4@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Unfavorite Test", "Description", "Body", articleUser)

	// First favorite the article
	article.favoriteBy(articleUser)

	var refreshedArticle ArticleModel
	test_db.First(&refreshedArticle, article.ID)
	asserts.Equal(uint(1), refreshedArticle.favoritesCount())

	// Now unfavorite
	err := refreshedArticle.unFavoriteBy(articleUser)
	asserts.NoError(err, "Article should be unfavorited successfully")

	test_db.First(&refreshedArticle, article.ID)
	count := refreshedArticle.favoritesCount()
	asserts.Equal(uint(0), count, "Favorites count should be 0 after unfavoriting")

	isFav := refreshedArticle.isFavoriteBy(articleUser)
	asserts.False(isFav, "Article should not be favorited after unfavoriting")
}

// Test 5: Test Article setTags functionality
func TestArticleSetTags(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser5", "test5@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Tags Test", "Description", "Body", articleUser)

	tags := []string{"golang", "testing", "backend"}
	err := article.setTags(tags)
	asserts.NoError(err, "Tags should be set successfully")

	test_db.Save(&article)

	var refreshedArticle ArticleModel
	test_db.Preload("Tags").First(&refreshedArticle, article.ID)
	asserts.Equal(3, len(refreshedArticle.Tags), "Article should have 3 tags")
}

// Test 6: Test TagModel creation and uniqueness
func TestTagModelCreation(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	tag1 := TagModel{Tag: "golang"}
	err := test_db.Create(&tag1).Error
	asserts.NoError(err, "Tag should be created successfully")
	asserts.NotZero(tag1.ID)

	// Test unique constraint
	tag2 := TagModel{Tag: "golang"}
	err = test_db.Create(&tag2).Error
	asserts.Error(err, "Duplicate tag should fail due to unique constraint")
}

// Test 7: Test getAllTags function
func TestGetAllTags(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	// Create some tags
	test_db.Create(&TagModel{Tag: "tag1"})
	test_db.Create(&TagModel{Tag: "tag2"})
	test_db.Create(&TagModel{Tag: "tag3"})

	tags, err := getAllTags()
	asserts.NoError(err, "Should retrieve all tags successfully")
	asserts.GreaterOrEqual(len(tags), 3, "Should have at least 3 tags")
}

// Test 8: Test FindOneArticle function
func TestFindOneArticle(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser6", "test6@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Find One Test", "Description", "Body", articleUser)

	// Use the Model field from gorm.Model
	foundArticle, err := FindOneArticle(&ArticleModel{Model: gorm.Model{ID: article.ID}})
	asserts.NoError(err, "Should find article successfully")
	asserts.Equal(article.ID, foundArticle.ID)
	asserts.Equal(article.Title, foundArticle.Title)
}

// Test 9: Test Article Update function
func TestArticleUpdate(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser7", "test7@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Update Test", "Description", "Body", articleUser)

	err := article.Update(map[string]interface{}{
		"title":       "Updated Title",
		"description": "Updated Description",
	})
	asserts.NoError(err, "Article should be updated successfully")

	var updatedArticle ArticleModel
	test_db.First(&updatedArticle, article.ID)
	asserts.Equal("Updated Title", updatedArticle.Title)
	asserts.Equal("Updated Description", updatedArticle.Description)
}

// Test 10: Test SaveOne function
func TestSaveOne(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser8", "test8@example.com")
	articleUser := GetArticleUserModel(user)

	article := ArticleModel{
		Title:       "Save Test",
		Slug:        "save-test",
		Description: "Description",
		Body:        "Body",
		AuthorID:    articleUser.ID,
	}

	err := SaveOne(&article)
	asserts.NoError(err, "Should save article successfully")
	asserts.NotZero(article.ID, "Article ID should be set after saving")
}

// Test 11: Test DeleteArticleModel function
func TestDeleteArticleModel(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser9", "test9@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Delete Test", "Description", "Body", articleUser)

	err := DeleteArticleModel(&ArticleModel{Model: gorm.Model{ID: article.ID}})
	asserts.NoError(err, "Article should be deleted successfully")

	var count int
	test_db.Model(&ArticleModel{}).Where("id = ?", article.ID).Count(&count)
	asserts.Equal(0, count, "Article should not exist after deletion")
}

// Test 12: Test CommentModel creation
func TestCommentModelCreation(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser10", "test10@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Comment Test", "Description", "Body", articleUser)

	comment := CommentModel{
		Body:      "Test comment body",
		ArticleID: article.ID,
		AuthorID:  articleUser.ID,
	}

	err := test_db.Create(&comment).Error
	asserts.NoError(err, "Comment should be created successfully")
	asserts.NotZero(comment.ID)
	asserts.Equal("Test comment body", comment.Body)
}

// Test 13: Test Article getComments function
func TestArticleGetComments(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser11", "test11@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Comments Test", "Description", "Body", articleUser)

	// Create comments
	test_db.Create(&CommentModel{
		Body:      "Comment 1",
		ArticleID: article.ID,
		AuthorID:  articleUser.ID,
	})
	test_db.Create(&CommentModel{
		Body:      "Comment 2",
		ArticleID: article.ID,
		AuthorID:  articleUser.ID,
	})

	err := article.getComments()
	asserts.NoError(err, "Should get comments successfully")
	asserts.Equal(2, len(article.Comments), "Should have 2 comments")
}

// Test 14: Test DeleteCommentModel function
func TestDeleteCommentModel(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser12", "test12@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Delete Comment Test", "Description", "Body", articleUser)

	comment := CommentModel{
		Body:      "Comment to delete",
		ArticleID: article.ID,
		AuthorID:  articleUser.ID,
	}
	test_db.Create(&comment)

	err := DeleteCommentModel(&CommentModel{Model: gorm.Model{ID: comment.ID}})
	asserts.NoError(err, "Comment should be deleted successfully")

	var count int
	test_db.Model(&CommentModel{}).Where("id = ?", comment.ID).Count(&count)
	asserts.Equal(0, count, "Comment should not exist after deletion")
}

// Test 15: Test FindManyArticle with no filters
func TestFindManyArticleNoFilter(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser13", "test13@example.com")
	articleUser := GetArticleUserModel(user)

	// Create multiple articles
	createTestArticle("Article 1", "Desc 1", "Body 1", articleUser)
	createTestArticle("Article 2", "Desc 2", "Body 2", articleUser)
	createTestArticle("Article 3", "Desc 3", "Body 3", articleUser)

	articles, count, err := FindManyArticle("", "", "20", "0", "")
	asserts.NoError(err, "Should find articles successfully")
	asserts.GreaterOrEqual(len(articles), 3, "Should have at least 3 articles")
	asserts.GreaterOrEqual(count, 3, "Count should be at least 3")
}

// Test 16: Test FindManyArticle with author filter
func TestFindManyArticleByAuthor(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user1 := createTestUser("author1", "author1@example.com")
	user2 := createTestUser("author2", "author2@example.com")
	articleUser1 := GetArticleUserModel(user1)
	articleUser2 := GetArticleUserModel(user2)

	createTestArticle("Author1 Article", "Desc", "Body", articleUser1)
	createTestArticle("Author2 Article", "Desc", "Body", articleUser2)

	articles, count, err := FindManyArticle("", "author1", "20", "0", "")
	asserts.NoError(err, "Should find articles by author successfully")
	asserts.GreaterOrEqual(len(articles), 1, "Should have at least 1 article by author1")
	asserts.GreaterOrEqual(count, 1, "Count should be at least 1")
}

// Test 17: Test FindManyArticle with tag filter
func TestFindManyArticleByTag(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser14", "test14@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Tagged Article", "Desc", "Body", articleUser)

	// Add tag to article
	article.setTags([]string{"golang"})
	test_db.Save(&article)

	articles, count, err := FindManyArticle("golang", "", "20", "0", "")
	asserts.NoError(err, "Should find articles by tag successfully")
	asserts.GreaterOrEqual(len(articles), 1, "Should have at least 1 article with golang tag")
	asserts.GreaterOrEqual(count, 1, "Count should be at least 1")
}

// =============================================================================
// VALIDATOR TESTS
// =============================================================================

// Test 18: Test ArticleModelValidator with valid data
func TestArticleModelValidatorValid(t *testing.T) {
	asserts := assert.New(t)

	validator := NewArticleModelValidator()
	asserts.Empty(validator.Article.Title, "New validator should have empty title")

	validator.Article.Title = "Test Title"
	validator.Article.Description = "Test Description"
	validator.Article.Body = "Test Body"
	validator.Article.Tags = []string{"tag1", "tag2"}

	asserts.Equal("Test Title", validator.Article.Title)
	asserts.Equal(2, len(validator.Article.Tags))
}

// Test 19: Test NewArticleModelValidatorFillWith
func TestNewArticleModelValidatorFillWith(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	user := createTestUser("testuser15", "test15@example.com")
	articleUser := GetArticleUserModel(user)
	article := createTestArticle("Existing Article", "Existing Desc", "Existing Body", articleUser)

	// Add tags
	article.setTags([]string{"tag1", "tag2"})
	test_db.Preload("Tags").First(&article, article.ID)

	validator := NewArticleModelValidatorFillWith(article)
	asserts.Equal(article.Title, validator.Article.Title)
	asserts.Equal(article.Description, validator.Article.Description)
	asserts.Equal(article.Body, validator.Article.Body)
	asserts.Equal(2, len(validator.Article.Tags))
}

// Test 20: Test CommentModelValidator
func TestCommentModelValidator(t *testing.T) {
	asserts := assert.New(t)

	validator := NewCommentModelValidator()
	asserts.Empty(validator.Comment.Body, "New comment validator should have empty body")

	validator.Comment.Body = "Test comment"
	asserts.Equal("Test comment", validator.Comment.Body)
}

// =============================================================================
// SERIALIZER TESTS
// =============================================================================

// Test 21: Test TagSerializer Response
func TestTagSerializerResponse(t *testing.T) {
	asserts := assert.New(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	tagModel := TagModel{Tag: "test-tag"}
	serializer := TagSerializer{C: c, TagModel: tagModel}

	response := serializer.Response()
	asserts.Equal("test-tag", response)
}

// Test 22: Test TagsSerializer Response
func TestTagsSerializerResponse(t *testing.T) {
	asserts := assert.New(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	tags := []TagModel{
		{Tag: "tag1"},
		{Tag: "tag2"},
		{Tag: "tag3"},
	}

	serializer := TagsSerializer{C: c, Tags: tags}
	response := serializer.Response()

	asserts.Equal(3, len(response))
	asserts.Contains(response, "tag1")
	asserts.Contains(response, "tag2")
	asserts.Contains(response, "tag3")
}

// Test 23: Test ArticleUserSerializer Response
func TestArticleUserSerializerResponse(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	user := createTestUser("testuser16", "test16@example.com")
	articleUser := GetArticleUserModel(user)

	// Set my_user_model in context (required by ProfileSerializer)
	c.Set("my_user_model", user)

	serializer := ArticleUserSerializer{C: c, ArticleUserModel: articleUser}
	response := serializer.Response()

	asserts.Equal("testuser16", response.Username)
}

// Test 24: Test CommentSerializer Response
func TestCommentSerializerResponse(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	user := createTestUser("testuser17", "test17@example.com")
	articleUser := GetArticleUserModel(user)

	comment := CommentModel{
		Body:     "Test comment body",
		AuthorID: articleUser.ID,
		Author:   articleUser,
	}
	test_db.Create(&comment)

	// Load author relationship
	test_db.Model(&comment).Related(&comment.Author, "Author")
	test_db.Model(&comment.Author).Related(&comment.Author.UserModel)

	c.Set("my_user_model", user)

	serializer := CommentSerializer{C: c, CommentModel: comment}
	response := serializer.Response()

	asserts.Equal("Test comment body", response.Body)
	asserts.NotZero(response.ID)
	asserts.NotEmpty(response.CreatedAt)
}

// Test 25: Test CommentsSerializer Response
func TestCommentsSerializerResponse(t *testing.T) {
	asserts := assert.New(t)
	setupTestDB()
	defer teardownTestDB()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	user := createTestUser("testuser18", "test18@example.com")
	articleUser := GetArticleUserModel(user)

	comments := []CommentModel{
		{Body: "Comment 1", AuthorID: articleUser.ID, Author: articleUser},
		{Body: "Comment 2", AuthorID: articleUser.ID, Author: articleUser},
	}

	for i := range comments {
		test_db.Create(&comments[i])
		test_db.Model(&comments[i]).Related(&comments[i].Author, "Author")
		test_db.Model(&comments[i].Author).Related(&comments[i].Author.UserModel)
	}

	c.Set("my_user_model", user)

	serializer := CommentsSerializer{C: c, Comments: comments}
	response := serializer.Response()

	asserts.Equal(2, len(response))
	asserts.Equal("Comment 1", response[0].Body)
	asserts.Equal("Comment 2", response[1].Body)
}

// =============================================================================
// TEST MAIN
// =============================================================================

func TestMain(m *testing.M) {
	exitVal := m.Run()
	os.Exit(exitVal)
}
