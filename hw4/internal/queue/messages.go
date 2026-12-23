package queue

const (
	Requests = "payment.requests"
	Results  = "payment.results"
)

type Request struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

type Result struct {
	OrderID string `json:"order_id"`
	Paid    bool   `json:"paid"`
}
