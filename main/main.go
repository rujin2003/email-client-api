package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"os"
	
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

// Structs for API requests
type OrderItem struct {
	ProductID    string  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	ProductImage string  `json:"product_image"`
	Quantity     int     `json:"quantity"`
	Price        float64 `json:"price"`
	Size         string  `json:"size"`
}

type OrderRequest struct {
	OrderID           string      `json:"order_id"`
	UserID            string      `json:"user_id"`
	CustomerEmail     string      `json:"customer_email"`
	CustomerName      string      `json:"customer_name"`
	Status            string      `json:"status"`
	TotalAmount       float64     `json:"total_amount"`
	ShippingAddress   string      `json:"shipping_address"`
	TrackingNumber    string      `json:"tracking_number"`
	EstimatedDelivery *time.Time  `json:"estimated_delivery"`
	Items             []OrderItem `json:"items"`
	CountryCode       string      `json:"country_code"`
	PromoCode         string      `json:"promo_code"`
	DiscountAmount    float64     `json:"discount_amount"`
	PaymentID         string      `json:"payment_id"`
	CreatedAt         time.Time   `json:"created_at"`
}

type ContactRequest struct {
	UserID    string `json:"user_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Subject   string `json:"subject"`
	Message   string `json:"message"`
	Source    string `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

// Email configuration
type EmailConfig struct {
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	AdminEmail   string
	FromEmail    string
	FromName     string
}

var emailConfig EmailConfig

func init() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
	
	emailConfig = EmailConfig{
		SMTPHost:     getEnvOrDefault("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     getEnvOrDefault("SMTP_PORT", "587"),
		SMTPUser:     getEnvOrDefault("SMTP_USER", ""),
		SMTPPassword: getEnvOrDefault("SMTP_PASSWORD", ""),
		AdminEmail:   getEnvOrDefault("ADMIN_EMAIL", ""),
		FromEmail:    getEnvOrDefault("FROM_EMAIL", ""),
		FromName:     getEnvOrDefault("FROM_NAME", "Your Store"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Send email function
func sendEmail(to, subject, body string) error {
	auth := smtp.PlainAuth("", emailConfig.SMTPUser, emailConfig.SMTPPassword, emailConfig.SMTPHost)
	
	from := fmt.Sprintf("%s <%s>", emailConfig.FromName, emailConfig.FromEmail)
	msg := fmt.Sprintf("From: %s\nTo: %s\nSubject: %s\nMIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n%s",
		from, to, subject, body)
	
	addr := emailConfig.SMTPHost + ":" + emailConfig.SMTPPort
	return smtp.SendMail(addr, auth, emailConfig.FromEmail, []string{to}, []byte(msg))
}

// Order confirmation email templates
func generateCustomerOrderEmail(order OrderRequest) string {
	itemsHTML := ""
	for _, item := range order.Items {
		itemsHTML += fmt.Sprintf(`
			<tr>
				<td style="padding: 10px; border-bottom: 1px solid #ddd;">
					<img src="%s" alt="%s" style="width: 50px; height: 50px; object-fit: cover; margin-right: 10px; vertical-align: middle;">
					%s
				</td>
				<td style="padding: 10px; border-bottom: 1px solid #ddd; text-align: center;">%s</td>
				<td style="padding: 10px; border-bottom: 1px solid #ddd; text-align: center;">%d</td>
				<td style="padding: 10px; border-bottom: 1px solid #ddd; text-align: right;">$%.2f</td>
			</tr>`,
			item.ProductImage, item.ProductName, item.ProductName, item.Size, item.Quantity, item.Price)
	}

	deliveryInfo := ""
	if order.EstimatedDelivery != nil {
		deliveryInfo = fmt.Sprintf("<p><strong>Estimated Delivery:</strong> %s</p>", order.EstimatedDelivery.Format("January 2, 2006"))
	}

	trackingInfo := ""
	if order.TrackingNumber != "" {
		trackingInfo = fmt.Sprintf("<p><strong>Tracking Number:</strong> %s</p>", order.TrackingNumber)
	}

	discountInfo := ""
	if order.DiscountAmount > 0 {
		discountInfo = fmt.Sprintf(`
			<tr>
				<td colspan="3" style="padding: 10px; text-align: right;"><strong>Discount:</strong></td>
				<td style="padding: 10px; text-align: right; color: #28a745;">-$%.2f</td>
			</tr>`, order.DiscountAmount)
	}

	return fmt.Sprintf(`
	<html>
	<head>
		<style>
			body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
			.container { max-width: 600px; margin: 0 auto; padding: 20px; }
			.header { background: #007bff; color: white; padding: 20px; text-align: center; }
			.content { padding: 20px; }
			table { width: 100%%; border-collapse: collapse; margin: 20px 0; }
			th { background: #f8f9fa; padding: 10px; text-align: left; border-bottom: 2px solid #ddd; }
			.total-row { background: #f8f9fa; font-weight: bold; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h1>Order Confirmation</h1>
			</div>
			<div class="content">
				<h2>Thank you for your order, %s!</h2>
				<p>We've received your order and are preparing it for shipment.</p>
				
				<h3>Order Details</h3>
				<p><strong>Order ID:</strong> %s</p>
				<p><strong>Order Date:</strong> %s</p>
				<p><strong>Status:</strong> %s</p>
				%s
				%s
				
				<h3>Shipping Address</h3>
				<p>%s</p>
				
				<h3>Order Items</h3>
				<table>
					<tr>
						<th>Product</th>
						<th>Size</th>
						<th>Quantity</th>
						<th>Price</th>
					</tr>
					%s
					%s
					<tr class="total-row">
						<td colspan="3" style="padding: 10px; text-align: right;"><strong>Total:</strong></td>
						<td style="padding: 10px; text-align: right;"><strong>$%.2f</strong></td>
					</tr>
				</table>
				
				<p>We'll send you another email when your order ships with tracking information.</p>
				<p>If you have any questions, please contact our customer service.</p>
				
				<p>Thank you for shopping with us!</p>
			</div>
		</div>
	</body>
	</html>`,
		order.CustomerName, order.OrderID, order.CreatedAt.Format("January 2, 2006"),
		strings.Title(order.Status), deliveryInfo, trackingInfo, order.ShippingAddress,
		itemsHTML, discountInfo, order.TotalAmount)
}

func generateAdminOrderEmail(order OrderRequest) string {
	itemsHTML := ""
	for _, item := range order.Items {
		itemsHTML += fmt.Sprintf(`
			<tr>
				<td style="padding: 8px; border-bottom: 1px solid #ddd;">%s</td>
				<td style="padding: 8px; border-bottom: 1px solid #ddd;">%s</td>
				<td style="padding: 8px; border-bottom: 1px solid #ddd; text-align: center;">%d</td>
				<td style="padding: 8px; border-bottom: 1px solid #ddd; text-align: right;">$%.2f</td>
			</tr>`,
			item.ProductName, item.Size, item.Quantity, item.Price)
	}

	return fmt.Sprintf(`
	<html>
	<head>
		<style>
			body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
			.container { max-width: 700px; margin: 0 auto; padding: 20px; }
			.header { background: #dc3545; color: white; padding: 20px; text-align: center; }
			table { width: 100%%; border-collapse: collapse; margin: 10px 0; }
			th { background: #f8f9fa; padding: 8px; text-align: left; border-bottom: 1px solid #ddd; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h1>🚨 New Order Received</h1>
			</div>
			<div style="padding: 20px;">
				<h2>Order Details</h2>
				<table>
					<tr><th>Order ID</th><td>%s</td></tr>
					<tr><th>Customer</th><td>%s (%s)</td></tr>
					<tr><th>Date</th><td>%s</td></tr>
					<tr><th>Status</th><td>%s</td></tr>
					<tr><th>Total</th><td><strong>$%.2f</strong></td></tr>
					<tr><th>Payment ID</th><td>%s</td></tr>
					<tr><th>Country</th><td>%s</td></tr>
					<tr><th>Promo Code</th><td>%s</td></tr>
					<tr><th>Discount</th><td>$%.2f</td></tr>
				</table>
				
				<h3>Shipping Address</h3>
				<p>%s</p>
				
				<h3>Items Ordered</h3>
				<table>
					<tr>
						<th>Product</th>
						<th>Size</th>
						<th>Quantity</th>
						<th>Price</th>
					</tr>
					%s
				</table>
				
				<p><strong>Action Required:</strong> Please process this order in your admin panel.</p>
			</div>
		</div>
	</body>
	</html>`,
		order.OrderID, order.CustomerName, order.CustomerEmail, order.CreatedAt.Format("January 2, 2006 at 3:04 PM"),
		strings.Title(order.Status), order.TotalAmount, order.PaymentID, order.CountryCode,
		order.PromoCode, order.DiscountAmount, order.ShippingAddress, itemsHTML)
}

// Contact form email template
func generateContactEmail(contact ContactRequest) string {
	return fmt.Sprintf(`
	<html>
	<head>
		<style>
			body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
			.container { max-width: 600px; margin: 0 auto; padding: 20px; }
			.header { background: #28a745; color: white; padding: 20px; text-align: center; }
			.content { padding: 20px; background: #f8f9fa; margin: 20px 0; border-radius: 5px; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h1>📩 New Contact Form Submission</h1>
			</div>
			<div style="padding: 20px;">
				<h2>Contact Details</h2>
				<p><strong>Name:</strong> %s</p>
				<p><strong>Email:</strong> %s</p>
				<p><strong>Subject:</strong> %s</p>
				<p><strong>Source:</strong> %s</p>
				<p><strong>Date:</strong> %s</p>
				
				<h3>Message</h3>
				<div class="content">
					<p>%s</p>
				</div>
				
				<p><strong>Reply to:</strong> %s</p>
			</div>
		</div>
	</body>
	</html>`,
		contact.Name, contact.Email, contact.Subject, contact.Source,
		contact.CreatedAt.Format("January 2, 2006 at 3:04 PM"),
		strings.ReplaceAll(contact.Message, "\n", "<br>"), contact.Email)
}

// API Handlers
func handleOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var order OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if order.CustomerEmail == "" || order.CustomerName == "" || order.OrderID == "" {
		http.Error(w, "Missing required fields: customer_email, customer_name, order_id", http.StatusBadRequest)
		return
	}

	// Set created_at if not provided
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now()
	}

	// Send email to customer
	customerSubject := fmt.Sprintf("Order Confirmation - Order #%s", order.OrderID)
	customerBody := generateCustomerOrderEmail(order)
	
	if err := sendEmail(order.CustomerEmail, customerSubject, customerBody); err != nil {
		log.Printf("Failed to send customer email: %v", err)
		http.Error(w, "Failed to send customer email", http.StatusInternalServerError)
		return
	}

	// Send email to admin
	adminSubject := fmt.Sprintf("New Order #%s - $%.2f", order.OrderID, order.TotalAmount)
	adminBody := generateAdminOrderEmail(order)
	
	if err := sendEmail(emailConfig.AdminEmail, adminSubject, adminBody); err != nil {
		log.Printf("Failed to send admin email: %v", err)
		http.Error(w, "Failed to send admin email", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Order confirmation emails sent successfully",
	})
}

func handleContact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var contact ContactRequest
	if err := json.NewDecoder(r.Body).Decode(&contact); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if contact.Name == "" || contact.Email == "" || contact.Message == "" {
		http.Error(w, "Missing required fields: name, email, message", http.StatusBadRequest)
		return
	}

	// Set defaults
	if contact.Subject == "" {
		contact.Subject = "Contact Form Submission"
	}
	if contact.Source == "" {
		contact.Source = "website"
	}
	if contact.CreatedAt.IsZero() {
		contact.CreatedAt = time.Now()
	}

	// Send email to admin
	subject := fmt.Sprintf("Contact Form: %s", contact.Subject)
	body := generateContactEmail(contact)
	
	if err := sendEmail(emailConfig.AdminEmail, subject, body); err != nil {
		log.Printf("Failed to send contact email: %v", err)
		http.Error(w, "Failed to send contact email", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Contact form submitted successfully",
	})
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func main() {
	// Validate email configuration
	if emailConfig.SMTPUser == "" || emailConfig.SMTPPassword == "" || emailConfig.AdminEmail == "" || emailConfig.FromEmail == "" {
		log.Fatal("Missing required environment variables: SMTP_USER, SMTP_PASSWORD, ADMIN_EMAIL, FROM_EMAIL")
	}

	r := mux.NewRouter()
	
	// API routes
	r.HandleFunc("/api/mail/order", handleOrder).Methods("POST")
	r.HandleFunc("/api/mail/contact", handleContact).Methods("POST")
	r.HandleFunc("/health", healthCheck).Methods("GET")

	// Get port from environment or default to 8080
	port := getEnvOrDefault("PORT", "8080")
	
	log.Printf("Mailing API server starting on port %s", port)
	log.Printf("SMTP Host: %s:%s", emailConfig.SMTPHost, emailConfig.SMTPPort)
	log.Printf("Admin Email: %s", emailConfig.AdminEmail)
	
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}