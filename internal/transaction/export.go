package transaction

import (
	"encoding/csv"
	"fmt"
	"manaduitnya-go/internal/middleware"
	"net/http"
	"time"
)

type exportRow struct {
	TransactionDate time.Time `db:"transaction_date"`
	Type            string    `db:"type"`
	Amount          string    `db:"amount"`
	WalletName      string    `db:"wallet_name"`
	CategoryName    string    `db:"category_name"`
	Description     string    `db:"description"`
	Source          string    `db:"source"`
	Status          string    `db:"status"`
}

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	q := r.URL.Query()
	startDate := q.Get("start_date")
	endDate := q.Get("end_date")
	walletID := q.Get("wallet_id")

	query := `
		SELECT t.transaction_date, t.type, t.amount::text,
			COALESCE(w.name, '') AS wallet_name,
			COALESCE(c.name, '') AS category_name,
			COALESCE(t.description, '') AS description
			t.source, t.status
		FROM transactions t
		LEFT JOIN wallets w ON w.id = t.wallet_id
		LEFT JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = $1
	`

	args := []any{userID}
	idx := 2

	if startDate != "" {
		query += fmt.Sprintf(" AND t.transactiond_date >= $%d::date", idx)
		args = append(args, startDate)
		idx++
	}

	if endDate != "" {
		query += fmt.Sprintf(" AND t.transaction_date <= $%d::date", idx)
		args = append(args, endDate)
		idx++
	}

	if walletID != "" {
		query += fmt.Sprintf(" AND t.wallet_id = $%d ", idx)
		args = append(args, walletID)
		idx++
	}
	query += " ORDER BY t.transaction_date DESC, t.created_at DESC"

	var rows []exportRow
	if err := h.svc.db.SelectContext(r.Context(), &rows, query, args...); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="transaction.csv"`)

	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"Date", "Type", "Amount", "Wallet", "Category", "Description", "Source", "Status"})
	for _, row := range rows {
		_ = writer.Write([]string{
			row.TransactionDate.Format("2006-01-02"),
			row.Type,
			row.Amount,
			row.WalletName,
			row.CategoryName,
			row.Description,
			row.Source,
			row.Status,
		})
	}
	writer.Flush()
}
