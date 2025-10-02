/*
this is an unfinished experiment to create a gmail email sender using oauth2 and gin framework
it is not production ready and should not be used as is
*/

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Service struct {
	S *gmail.Service
}

type EmailPayload struct {
	To      string `json:"to"`
	From    string `json:"from"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type Token struct {
	ID           uint   `gorm:"primaryKey"`
	AccessToken  string `gorm:"not null"`
	TokenType    string `gorm:"not null"`
	RefreshToken string
	Expiry       time.Time
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

var tokenSource oauth2.TokenSource
var db *gorm.DB

func main() {
	// Initialize database
	var err error
	db, err = gorm.Open(sqlite.Open("tokens.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate the schema
	db.AutoMigrate(&Token{})

	config := &oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("CALLBACK_REDIRECT"),
		Scopes:       []string{gmail.MailGoogleComScope},
		Endpoint:     google.Endpoint,
	}

	router := gin.Default()

	router.POST("/send-email", func(c *gin.Context) {
		handleSendEmail(config, c)
	})
	router.GET("/auth", func(c *gin.Context) {
		handleAuth(config, c)
	})
	router.GET("/callback", func(c *gin.Context) {
		handleCallback(config, c)
	})

	log.Fatal(router.Run(":8080"))
}

func handleSendEmail(config *oauth2.Config, c *gin.Context) {
	var payload EmailPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if tokenSource == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No token source available"})
		return
	}

	token, err := tokenSource.Token()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get token"})
		return
	}
	client := config.Client(context.Background(), token)
	service, err := gmail.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve Gmail client"})
		return
	}

	err = SendEmail(service, payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Email sent successfully"})
}

func handleAuth(config *oauth2.Config, c *gin.Context) {
	url := config.AuthCodeURL("state", oauth2.AccessTypeOffline)
	log.Println(url)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func handleCallback(config *oauth2.Config, c *gin.Context) {
	code := c.Query("code")
	ctx := context.Background()
	token, err := config.Exchange(ctx, code, oauth2.AccessTypeOffline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to exchange authorization code for token"})
		return
	}

	tokenSource = config.TokenSource(ctx, token)
	t, err := tokenSource.Token()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve token from token source"})
		return
	}

	err = saveTokenToDB(t)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save token to database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Token stored successfully in database"})
}

func SendEmail(service *gmail.Service, payload EmailPayload) error {
	message := gmail.Message{
		Raw: encodeEmail(payload),
	}

	_, err := service.Users.Messages.Send(payload.From, &message).Do()
	return err
}

func encodeEmail(payload EmailPayload) string {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)

	headers := make(map[string]string)
	headers["From"] = payload.From
	headers["To"] = payload.To
	headers["Subject"] = payload.Subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = `multipart/alternative; boundary="` + writer.Boundary() + `"`

	for key, value := range headers {
		fmt.Fprintf(&buffer, "%s: %s\r\n", key, value)
	}
	fmt.Fprintf(&buffer, "\r\n")

	part, _ := writer.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {"text/plain; charset=UTF-8"},
		"Content-Transfer-Encoding": {"7bit"},
	})
	_, _ = part.Write([]byte(payload.Body))

	_ = writer.Close()

	return base64.StdEncoding.EncodeToString(buffer.Bytes())
}

func oldEncodeEmail(payload EmailPayload) string {
	email := "From: " + payload.From + "\r\n" +
		"To: " + payload.To + "\r\n" +
		"Subject: " + payload.Subject + "\r\n\r\n" +
		payload.Body

	return base64.StdEncoding.EncodeToString([]byte(email))
}

func saveTokenToDB(token *oauth2.Token) error {
	dbToken := Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}

	// Delete existing token and create new one
	db.Where("1 = 1").Delete(&Token{})
	return db.Create(&dbToken).Error
}

func getTokenFromDB() (*oauth2.Token, error) {
	var dbToken Token
	err := db.Last(&dbToken).Error
	if err != nil {
		return nil, err
	}

	return &oauth2.Token{
		AccessToken:  dbToken.AccessToken,
		TokenType:    dbToken.TokenType,
		RefreshToken: dbToken.RefreshToken,
		Expiry:       dbToken.Expiry,
	}, nil
}
