package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	gomail "gopkg.in/mail.v2"
	"html/template"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type GoMailService struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
}

func main() {
	router := gin.Default()
	smtpPort, err := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if err != nil {
		log.Fatal(err)
	}
	m := newGoMailService(os.Getenv("HOST"), smtpPort, "donotreply.binance.see@gmail.com", "kwsiiofxmowcgjwm")
	router.POST("/payment", func(c *gin.Context) {
		send(c, m)
	})
	err = router.Run("localhost:8080")
	if err != nil {
		log.Fatal(err)
	}

}
func send(c *gin.Context, m *GoMailService) {
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}
	// Restore the io.ReadCloser to its original state for further reads
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	// Step 1: Unmarshal only the model_type field
	var base BaseModel
	if err := json.Unmarshal(bodyBytes, &base); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	switch base.ModelType {
	case "Paypal":
		var model PaypalModel
		if err := json.Unmarshal(bodyBytes, &model); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		model.Date = time.Now()
		model.TransactionId = generateReceiptId(17)
		body, err := renderTmpl(model, getPaypalTmpl())

		if err != nil {
			panic(err)
		}
		err = m.sendMail(model.SenderEmail, strings.Split(model.Recipient, ","), model.Subject, body, model.ModelType)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	case "Bybit":
		var model BybitModel
		if err := json.Unmarshal(bodyBytes, &model); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		t := time.Now().UTC()
		model.TimeStamp = t.Format("2006-01-02 15:04:05") + "(UTC)"
		body, err := renderTmpl(model, getBybitTmpl())
		if err != nil {
			panic(err)
		}
		err = m.sendMail(model.SenderEmail, strings.Split(model.Recipient, ","), model.Subject, body, model.ModelType)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	case "Binance":
		var model BinanceModel
		if err := json.Unmarshal(bodyBytes, &model); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		body, err := renderTmpl(model, getBinanceTmpl())
		if err != nil {
			panic(err)
		}
		err = m.sendMail(model.SenderEmail, strings.Split(model.Recipient, ","), model.Subject, body, model.ModelType)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unknown model_type"})
		return
	}
	c.IndentedJSON(http.StatusOK, gin.H{"message": "success"})
}
func generateReceiptId(length int) string {
	charset := "01235456789ABCDEF"
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			log.Fatal(err)
		}
		result[i] = charset[n.Int64()]
	}
	return string(result)
}

func (s *GoMailService) sendMail(from string, to []string, subject, body, modelType string) error {
	message := gomail.NewMessage()
	message.SetHeader("From", modelType+"<"+from+">")
	message.SetHeader("To", to...)
	message.SetHeader("Subject", subject)
	message.SetBody("text/html", body)
	dialer := gomail.NewDialer(s.SMTPHost, s.SMTPPort, s.Username, s.Password)
	dialer.StartTLSPolicy = gomail.MandatoryStartTLS
	if err := dialer.DialAndSend(message); err != nil {
		fmt.Println("error sending email", err)
		panic(err)
	} else {
		fmt.Println("email sent successfully")
		return nil
	}
}
func renderTmpl(data interface{}, html string) (string, error) {
	tmpl, err := template.New("email").Parse(html)
	if err != nil {
		return "", err
	}
	var buffer bytes.Buffer
	if err = tmpl.Execute(&buffer, data); err != nil {
		return "", err
	}
	return buffer.String(), nil
}
func newGoMailService(host string, port int, username, password string) *GoMailService {
	return &GoMailService{
		SMTPHost: host,
		SMTPPort: port,
		Username: username,
		Password: password,
	}
}
func getBybitTmpl() string {
	return BybitTemplate
}
func getBinanceTmpl() string {
	return BinanceTemplate
}
func getPaypalTmpl() string {
	return PaypalTemplate
}

/*
{
		"amount":        "200.00",
		"date":          "2025-06-17T03:10:00Z",
		"name":          "Ade Richie",
		"subject":       "$200 Pending Payment",
		"recipient":     "oladapoadam27@gmail.com",
		"sender":        "Rehab Inc",
		"sender_email":   "paypal@service.com",
		"telegram_id":    "Otunba19",
		"transaction_id": "generateReceiptId(17)"
		Pass: glifhvqlrgtlsxjj     mraoczcaqsflynlo    spnhmlrwcgoydyhd binance: kwsiiofxmowcgjwm
	}
*/
