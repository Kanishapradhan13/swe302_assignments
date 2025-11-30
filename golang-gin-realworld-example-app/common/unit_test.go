package common

import (
	"bytes"
	"errors"
	"time"
	"github.com/dgrijalva/jwt-go"
	"github.com/stretchr/testify/assert"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestConnectingDatabase(t *testing.T) {
	asserts := assert.New(t)
	db := Init()
	// Test create & close DB
	_, err := os.Stat("./../gorm.db")
	asserts.NoError(err, "Db should exist")
	asserts.NoError(db.DB().Ping(), "Db should be able to ping")

	// Test get a connecting from connection pools
	connection := GetDB()
	asserts.NoError(connection.DB().Ping(), "Db should be able to ping")
	db.Close()

	// Test DB exceptions
	os.Chmod("./../gorm.db", 0000)
	db = Init()
	asserts.Error(db.DB().Ping(), "Db should not be able to ping")
	db.Close()
	os.Chmod("./../gorm.db", 0644)
}

func TestConnectingTestDatabase(t *testing.T) {
	asserts := assert.New(t)
	// Test create & close DB
	db := TestDBInit()
	_, err := os.Stat("./../gorm_test.db")
	asserts.NoError(err, "Db should exist")
	asserts.NoError(db.DB().Ping(), "Db should be able to ping")
	db.Close()

	// Test testDB exceptions
	os.Chmod("./../gorm_test.db", 0000)
	db = TestDBInit()
	_, err = os.Stat("./../gorm_test.db")
	asserts.NoError(err, "Db should exist")
	asserts.Error(db.DB().Ping(), "Db should not be able to ping")
	os.Chmod("./../gorm_test.db", 0644)

	// Test close delete DB
	TestDBFree(db)
	_, err = os.Stat("./../gorm_test.db")

	asserts.Error(err, "Db should not exist")
}

func TestRandString(t *testing.T) {
	asserts := assert.New(t)

	var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	str := RandString(0)
	asserts.Equal(str, "", "length should be ''")

	str = RandString(10)
	asserts.Equal(len(str), 10, "length should be 10")
	for _, ch := range str {
		asserts.Contains(letters, ch, "char should be a-z|A-Z|0-9")
	}
}

func TestGenToken(t *testing.T) {
	asserts := assert.New(t)

	token := GenToken(2)

	asserts.IsType(token, string("token"), "token type should be string")
	asserts.Len(token, 115, "JWT's length should be 115")
}

func TestNewValidatorError(t *testing.T) {
	asserts := assert.New(t)

	type Login struct {
		Username string `form:"username" json:"username" binding:"required,alphanum,min=4,max=255"`
		Password string `form:"password" json:"password" binding:"required,min=8,max=255"`
	}

	var requestTests = []struct {
		bodyData       string
		expectedCode   int
		responseRegexg string
		msg            string
	}{
		{
			`{"username": "wangzitian0","password": "0123456789"}`,
			http.StatusOK,
			`{"status":"you are logged in"}`,
			"valid data and should return StatusCreated",
		},
		{
			`{"username": "wangzitian0","password": "01234567866"}`,
			http.StatusUnauthorized,
			`{"errors":{"user":"wrong username or password"}}`,
			"wrong login status should return StatusUnauthorized",
		},
		{
			`{"username": "wangzitian0","password": "0122"}`,
			http.StatusUnprocessableEntity,
			`{"errors":{"Password":"{min: 8}"}}`,
			"invalid password of too short and should return StatusUnprocessableEntity",
		},
		{
			`{"username": "_wangzitian0","password": "0123456789"}`,
			http.StatusUnprocessableEntity,
			`{"errors":{"Username":"{key: alphanum}"}}`,
			"invalid username of non alphanum and should return StatusUnprocessableEntity",
		},
	}

	r := gin.Default()

	r.POST("/login", func(c *gin.Context) {
		var json Login
		if err := Bind(c, &json); err == nil {
			if json.Username == "wangzitian0" && json.Password == "0123456789" {
				c.JSON(http.StatusOK, gin.H{"status": "you are logged in"})
			} else {
				c.JSON(http.StatusUnauthorized, NewError("user", errors.New("wrong username or password")))
			}
		} else {
			c.JSON(http.StatusUnprocessableEntity, NewValidatorError(err))
		}
	})

	for _, testData := range requestTests {
		bodyData := testData.bodyData
		req, err := http.NewRequest("POST", "/login", bytes.NewBufferString(bodyData))
		req.Header.Set("Content-Type", "application/json")
		asserts.NoError(err)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		asserts.Equal(testData.expectedCode, w.Code, "Response Status - "+testData.msg)
		asserts.Regexp(testData.responseRegexg, w.Body.String(), "Response Content - "+testData.msg)
	}
}

func TestNewError(t *testing.T) {
	assert := assert.New(t)

	db := TestDBInit()
	type NotExist struct {
		heheda string
	}
	db.AutoMigrate(NotExist{})

	commenError := NewError("database", db.Find(NotExist{heheda: "heheda"}).Error)
	assert.IsType(commenError, commenError, "commenError should have right type")
	assert.Equal(map[string]interface{}(map[string]interface{}{"database": "no such table: not_exists"}),
		commenError.Errors, "commenError should have right error info")
}

// =============================================================================
// ADDITIONAL TESTS (Assignment 1 - Task 1.3)
// =============================================================================

// Test 7: Test JWT token generation with different user IDs
func TestGenTokenWithDifferentUserIDs(t *testing.T) {
	asserts := assert.New(t)

	// Test with user ID 1
	token1 := GenToken(1)
	asserts.NotEmpty(token1, "Token for user ID 1 should not be empty")
	asserts.IsType(token1, string("token"), "Token should be a string")

	// Test with user ID 100
	token100 := GenToken(100)
	asserts.NotEmpty(token100, "Token for user ID 100 should not be empty")
	asserts.NotEqual(token1, token100, "Tokens for different user IDs should be different")

	// Test with user ID 0
	token0 := GenToken(0)
	asserts.NotEmpty(token0, "Token for user ID 0 should not be empty")
}

// Test 8: Test JWT token expiration time
func TestGenTokenExpiration(t *testing.T) {
	asserts := assert.New(t)

	token := GenToken(5)

	// Parse the token to verify expiration
	parsed, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(NBSecretPassword), nil
	})

	asserts.NoError(err, "Token should be parseable")
	asserts.True(parsed.Valid, "Token should be valid")

	// Check claims
	if claims, ok := parsed.Claims.(jwt.MapClaims); ok {
		// Verify user ID is in claims
		id, idExists := claims["id"]
		asserts.True(idExists, "Token should contain 'id' claim")
		asserts.Equal(float64(5), id, "User ID should match")

		// Verify expiration is in claims and is in the future
		exp, expExists := claims["exp"]
		asserts.True(expExists, "Token should contain 'exp' claim")

		expTime := int64(exp.(float64))
		now := time.Now().Unix()
		asserts.Greater(expTime, now, "Token expiration should be in the future")

		// Verify expiration is approximately 24 hours from now
		expectedExp := time.Now().Add(time.Hour * 24).Unix()
		diff := expTime - expectedExp
		asserts.LessOrEqual(abs(diff), int64(5), "Expiration should be approximately 24 hours from now")
	} else {
		t.Fatal("Failed to parse token claims")
	}
}

// Helper function for absolute value
func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// Test 9: Test JWT token with invalid secret
func TestGenTokenInvalidSecret(t *testing.T) {
	asserts := assert.New(t)

	token := GenToken(10)

	// Try to parse with wrong secret
	_, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte("wrong_secret"), nil
	})

	asserts.Error(err, "Token should fail to parse with wrong secret")
}

// Test 10: Test NewError with different error types
func TestNewErrorWithDifferentTypes(t *testing.T) {
	asserts := assert.New(t)

	// Test with standard error
	err1 := NewError("validation", errors.New("field is required"))
	asserts.Equal("field is required", err1.Errors["validation"])

	// Test with custom error message
	err2 := NewError("authentication", errors.New("invalid credentials"))
	asserts.Equal("invalid credentials", err2.Errors["authentication"])
	asserts.Contains(err2.Errors, "authentication")

	// Test with database error
	err3 := NewError("database", errors.New("connection timeout"))
	asserts.Equal("connection timeout", err3.Errors["database"])
}

// Test 11: Test RandString with various lengths
func TestRandStringVariousLengths(t *testing.T) {
	asserts := assert.New(t)

	// Test with length 1
	str1 := RandString(1)
	asserts.Equal(1, len(str1), "Length should be 1")

	// Test with length 50
	str50 := RandString(50)
	asserts.Equal(50, len(str50), "Length should be 50")

	// Test with length 100
	str100 := RandString(100)
	asserts.Equal(100, len(str100), "Length should be 100")

	// Verify randomness - two calls should produce different strings
	str_a := RandString(20)
	str_b := RandString(20)
	asserts.NotEqual(str_a, str_b, "Two random strings should be different")
}

// Test 12: Test RandString character set
func TestRandStringCharacterSet(t *testing.T) {
	asserts := assert.New(t)

	validChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// Generate a random string and verify all characters are valid
	str := RandString(100)
	for _, ch := range str {
		asserts.Contains(validChars, string(ch), "All characters should be alphanumeric")
	}
}

// Test 13: Test CommonError structure
func TestCommonErrorStructure(t *testing.T) {
	asserts := assert.New(t)

	// Create a CommonError manually
	commonErr := CommonError{
		Errors: make(map[string]interface{}),
	}

	// Add multiple errors
	commonErr.Errors["field1"] = "error1"
	commonErr.Errors["field2"] = "error2"
	commonErr.Errors["field3"] = "error3"

	asserts.Equal(3, len(commonErr.Errors), "Should have 3 error entries")
	asserts.Equal("error1", commonErr.Errors["field1"])
	asserts.Equal("error2", commonErr.Errors["field2"])
	asserts.Equal("error3", commonErr.Errors["field3"])
}

// Test 14: Test Bind function with empty context
func TestBindWithContext(t *testing.T) {
	asserts := assert.New(t)

	gin.SetMode(gin.TestMode)

	// Create a test context with JSON data
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	type TestStruct struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}

	// Test with valid JSON
	jsonData := `{"name":"Test User","email":"test@example.com"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var testObj TestStruct
	err := Bind(c, &testObj)

	asserts.NoError(err, "Bind should succeed with valid data")
	asserts.Equal("Test User", testObj.Name)
	asserts.Equal("test@example.com", testObj.Email)
}

// Test 15: Test Bind function with invalid data
func TestBindWithInvalidData(t *testing.T) {
	asserts := assert.New(t)

	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	type TestStruct struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}

	// Test with invalid email
	jsonData := `{"name":"Test User","email":"invalid-email"}`
	c.Request, _ = http.NewRequest("POST", "/test", bytes.NewBufferString(jsonData))
	c.Request.Header.Set("Content-Type", "application/json")

	var testObj TestStruct
	err := Bind(c, &testObj)

	asserts.Error(err, "Bind should fail with invalid email format")
}
