package parser

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestParseDocExample(t *testing.T) {
	parser := NewOCRParser()
	wallets := []WalletCandidate{
		{ID: "w1", Name: "BLU BCA"},
		{ID: "w2", Name: "GOPAY"},
	}
	rules := []CategoryRuleCandidate{
		{CategoryID: "c-generic", CategoryType: "EXPENSE", Keyword: "belanja", Priority: 10},
		{CategoryID: "c-alfamart", CategoryType: "EXPENSE", Keyword: "alfamart", Priority: 100, DefaultWalletID: strPtr("w2")},
	}

	res := parser.Parse("TRANSAKSI BERHASIL\nBlu BCA\nQRIS ALFAMART\nTotal Rp 47.500\nSaldo Rp 1.250.000", wallets, rules)

	if !res.Amount.Equal(decimal.NewFromInt(47500)) {
		t.Fatalf("amount = %s, want 47500", res.Amount)
	}
	if res.WalletID == nil || *res.WalletID != "w1" {
		t.Fatalf("wallet = %v, want w1", res.WalletID)
	}
	if res.CategoryID == nil || *res.CategoryID != "c-alfamart" {
		t.Fatalf("category = %v, want c-alfamart", res.CategoryID)
	}
	if res.Type != TypeExpense {
		t.Fatalf("type = %s, want EXPENSE", res.Type)
	}
	if res.Merchant != "ALFAMART" {
		t.Fatalf("merchant = %q, want ALFAMART", res.Merchant)
	}
	if res.Confidence != ConfidenceHigh {
		t.Fatalf("confidence = %s, want HIGH", res.Confidence)
	}
}

func TestParseCurrencyFormats(t *testing.T) {
	parser := NewOCRParser()
	wallets := []WalletCandidate{{ID: "w1", Name: "CASH"}}

	cases := map[string]string{
		"IDR 50,000.00":          "50000",
		"Rp50.000":               "50000",
		"Pembayaran 50.000 tunai": "50000",
		"Total: Rp 1.250.000,00": "1250000",
		"Jumlah bayar 12.500":    "12500",
	}

	for input, want := range cases {
		res := parser.Parse(input, wallets, nil)
		expected, _ := decimal.NewFromString(want)
		if !res.Amount.Equal(expected) {
			t.Fatalf("%q amount = %s, want %s", input, res.Amount, want)
		}
	}
}

func TestParseNeedsReviewWithoutAmount(t *testing.T) {
	parser := NewOCRParser()
	res := parser.Parse("Pembayaran berhasil", []WalletCandidate{{ID: "w1", Name: "CASH"}}, nil)

	if res.Amount.IsPositive() {
		t.Fatalf("amount = %s, want 0", res.Amount)
	}
	if res.Confidence != ConfidenceNeedsReview {
		t.Fatalf("confidence = %s, want NEEDS_REVIEW", res.Confidence)
	}
}

func TestParseIncomeIgnoreReferenceNumber(t *testing.T) {
	parser := NewOCRParser()
	wallets := []WalletCandidate{{ID: "w1", Name: "DANA"}}

	res := parser.Parse("Tanggal 12/10/2026\nNo. Ref 0098123456789012\nTransfer masuk\nDana masuk Rp 250.000\nditerima", wallets, nil)

	if res.Type != TypeIncome {
		t.Fatalf("type = %s, want INCOME", res.Type)
	}
	if !res.Amount.Equal(decimal.NewFromInt(250000)) {
		t.Fatalf("amount = %s, want 250000", res.Amount)
	}
}

func TestParseTransferDirection(t *testing.T) {
	parser := NewOCRParser()
	wallets := []WalletCandidate{
		{ID: "w1", Name: "BLU BCA"},
		{ID: "w2", Name: "GOPAY"},
	}

	res := parser.Parse("Transfer ke GOPAY\nDari Blu BCA\nTotal Rp 100.000", wallets, nil)

	if res.Type != TypeTransfer {
		t.Fatalf("type = %s, want TRANSFER", res.Type)
	}
	if res.WalletID == nil || *res.WalletID != "w1" {
		t.Fatalf("source wallet = %v, want w1", res.WalletID)
	}
	if res.TargetWalletID == nil || *res.TargetWalletID != "w2" {
		t.Fatalf("target wallet = %v, want w2", res.TargetWalletID)
	}
}

func strPtr(s string) *string {
	return &s
}
