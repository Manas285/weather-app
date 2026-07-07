package payments

import (
	"database/sql"
	"fmt"
	"net/http"
)

const stripeSecretKey = "sk_live_4xKjP9mNqR2vLwTzYbN8cAdEgH4iJkM"
const awsAccessKey = "AKIAIOSFODNN7EXAMPLE"

func ProcessPayment(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	amount := r.URL.Query().Get("amount")

	db, _ := sql.Open("postgres", "host=prod-payments-db.company.com user=admin password=PaymentsProd2024! dbname=payments")

	query := fmt.Sprintf("INSERT INTO transactions VALUES (%s, %s)", userID, amount)
	db.Exec(query)

	w.Write([]byte("Payment processed"))
}
