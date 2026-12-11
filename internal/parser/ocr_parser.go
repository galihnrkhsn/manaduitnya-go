package parser

import (
	"regexp"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

type WalletCandidate struct {
	ID   string `db:"id"`
	Name string `db:"name"`
}

type CategoryRuleCandidate struct {
	CategoryID      string  `db:"category_id"`
	CategoryType    string  `db:"category_type"`
	Keyword         string  `db:"keyword"`
	DefaultWalletID *string `db:"default_wallet_id"`
	Priority        int     `db:"priority"`
}

type walletPattern struct {
	keyword string
	match   string
	re      *regexp.Regexp
}

type walletMatch struct {
	ID   string
	Name string
	Pos  int
}

type typeKeyword struct {
	keyword string
	txType  string
}

type OCRParser struct {
	priorityAmountRe *regexp.Regexp
	currencyAmountRe *regexp.Regexp
	thousandAmountRe *regexp.Regexp
}

func NewOCRParser() *OCRParser {
	return &OCRParser{
		priorityAmountRe: regexp.MustCompile(`(?i)\b(?:grand\s+total|total\s+bayar|total|jumlah\s+bayar|jumlah|nominal|debit|kredit)\s*[:=]?\s*(?:rp\.?|idr)?\s*([0-9][0-9.,]*)`),
		currencyAmountRe: regexp.MustCompile(`(?i)(?:rp\.?|idr)\s*([0-9][0-9.,]*)`),
		thousandAmountRe: regexp.MustCompile(`\b([0-9]{1,3}(?:[.,][0-9]{3})+(?:[.,][0-9]{2})?)\b`),
	}
}

// Parse menebak nominal, dompet, tipe, kategori, dan merchant dari teks OCR/email.
// Aturan umum: hasil tanpa nominal atau tanpa dompet ditandai NEEDS_REVIEW agar
// user melengkapinya di PWA dan saldo tidak berubah sebelum diverifikasi.
func (p *OCRParser) Parse(rawText string, wallets []WalletCandidate, rules []CategoryRuleCandidate) ParseResult {
	text := strings.TrimSpace(rawText)

	res := ParseResult{
		Amount:   p.extractAmount(text),
		Type:     p.detectType(text),
		Merchant: p.extractMerchant(text, wallets),
	}

	walletMatches := p.detectWallets(text, wallets)
	if len(walletMatches) > 0 {
		sourceWallet := walletMatches[0]
		res.WalletID = &sourceWallet.ID
		res.WalletName = &sourceWallet.Name
	}

	if len(walletMatches) >= 2 && res.Type == TypeExpense && containsKeyword(strings.ToLower(text), "transfer") {
		res.Type = TypeTransfer
	}

	if res.Type == TypeTransfer {
		sourceWallet, targetWallet := assignTransferWallets(text, walletMatches)
		if sourceWallet != nil {
			res.WalletID = &sourceWallet.ID
			res.WalletName = &sourceWallet.Name
		}
		if targetWallet != nil {
			res.TargetWalletID = &targetWallet.ID
			res.TargetWalletName = &targetWallet.Name
		}

		// Transfer tanpa dompet tujuan yang jelas lebih aman dicatat sebagai pengeluaran.
		if res.TargetWalletID == nil {
			res.Type = TypeExpense
		}
	}

	rule := p.matchCategory(text, rules, res.Type)
	if rule != nil {
		categoryID := rule.CategoryID
		res.CategoryID = &categoryID

		if res.WalletID == nil && rule.DefaultWalletID != nil && strings.TrimSpace(*rule.DefaultWalletID) != "" {
			res.WalletID = rule.DefaultWalletID
			for _, wallet := range wallets {
				if wallet.ID == *rule.DefaultWalletID {
					walletName := wallet.Name
					res.WalletName = &walletName
					break
				}
			}
		}
	}

	res.Confidence = ConfidenceHigh
	if res.Amount.LessThanOrEqual(decimal.Zero) || res.WalletID == nil {
		res.Confidence = ConfidenceNeedsReview
	}

	return res
}

var amountIgnoreKeywords = []string{
	"saldo", "poin", "point", "ref", "referensi", "nomor", "kode",
	"tanggal", "jam", "kartu", "rekening", "telp", "phone", "limit",
}

// extractAmount memprioritaskan angka di sekitar kata kunci total pembayaran,
// lalu format mata uang (Rp/IDR), dan terakhir angka dengan pemisah ribuan.
func (p *OCRParser) extractAmount(text string) decimal.Decimal {
	for _, span := range p.priorityAmountRe.FindAllStringSubmatchIndex(text, -1) {
		if len(span) < 4 || isAmountIgnored(text, span[2]) {
			continue
		}
		if value, ok := parseAmount(text[span[2]:span[3]]); ok {
			return value
		}
	}

	for _, span := range p.currencyAmountRe.FindAllStringSubmatchIndex(text, -1) {
		if len(span) < 4 || isAmountIgnored(text, span[2]) {
			continue
		}
		if value, ok := parseAmount(text[span[2]:span[3]]); ok {
			return value
		}
	}

	largest := decimal.Zero
	for _, span := range p.thousandAmountRe.FindAllStringSubmatchIndex(text, -1) {
		if len(span) < 4 || isAmountIgnored(text, span[2]) {
			continue
		}
		if value, ok := parseAmount(text[span[2]:span[3]]); ok && value.GreaterThan(largest) {
			largest = value
		}
	}

	return largest
}

// isAmountIgnored membuang angka yang bukan nominal, mis. saldo, poin, nomor
// referensi, tanggal, limit kartu, atau nomor rekening.
func isAmountIgnored(text string, start int) bool {
	if start <= 0 {
		return false
	}

	prefixStart := start - 24
	if prefixStart < 0 {
		prefixStart = 0
	}

	prefix := strings.ToLower(text[prefixStart:start])
	for _, keyword := range amountIgnoreKeywords {
		if strings.Contains(prefix, keyword) {
			return true
		}
	}

	return false
}

func parseAmount(raw string) (decimal.Decimal, bool) {
	cleaned := strings.TrimRight(strings.TrimSpace(raw), ".,")
	if cleaned == "" {
		return decimal.Zero, false
	}

	digits := 0
	for _, char := range cleaned {
		if char >= '0' && char <= '9' {
			digits++
		}
	}

	// Angka tanpa pemisah ribuan yang terlalu panjang biasanya nomor referensi.
	if digits == 0 || digits > 12 {
		return decimal.Zero, false
	}

	value, err := normalizeAmountString(cleaned)
	if err != nil || !value.IsPositive() {
		return decimal.Zero, false
	}

	return value, true
}

func normalizeAmountString(s string) (decimal.Decimal, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, ".") && strings.Contains(s, ",") {
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(s, ".", "")
			s = strings.ReplaceAll(s, ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	} else if strings.Contains(s, ".") {
		parts := strings.Split(s, ".")
		if len(parts[len(parts)-1]) == 3 {
			s = strings.ReplaceAll(s, ".", "")
		}
	} else if strings.Contains(s, ",") {
		parts := strings.Split(s, ",")
		if len(parts[len(parts)-1]) == 3 {
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.ReplaceAll(s, ",", ".")
		}
	}
	return decimal.NewFromString(s)
}

var walletPatterns = buildWalletPatterns([]walletPattern{
	{keyword: "blu bca", match: "blu"},
	{keyword: "bca digital", match: "blu"},
	{keyword: "blu", match: "blu"},
	{keyword: "bca syariah", match: "bca syariah"},
	{keyword: "wondr by bni", match: "wondr"},
	{keyword: "wondr", match: "wondr"},
	{keyword: "bank jago", match: "jago"},
	{keyword: "jago", match: "jago"},
	{keyword: "bni", match: "bni"},
	{keyword: "shopeepay", match: "shopeepay"},
	{keyword: "shopee pay", match: "shopeepay"},
	{keyword: "spay", match: "shopeepay"},
	{keyword: "gopay", match: "gopay"},
	{keyword: "go pay", match: "gopay"},
	{keyword: "gojek", match: "gopay"},
	{keyword: "linkaja", match: "linkaja"},
	{keyword: "klik indomaret", match: "indomaret"},
	{keyword: "indomaret", match: "indomaret"},
	{keyword: "alfagift", match: "alfagift"},
	{keyword: "alfamart", match: "alfagift"},
	{keyword: "tarik tunai", match: "cash"},
	{keyword: "uang tunai", match: "cash"},
	{keyword: "tunai", match: "cash"},
	{keyword: "cash", match: "cash"},
})

func buildWalletPatterns(patterns []walletPattern) []walletPattern {
	for index := range patterns {
		patterns[index].re = regexp.MustCompile(`(?i)(^|[^a-z0-9])` + regexp.QuoteMeta(patterns[index].keyword) + `([^a-z0-9]|$)`)
	}
	return patterns
}

// detectWallets mencocokkan nama dompet user lebih dulu, lalu pola penyedia
// (Blu BCA, BCA Syariah, wondr BNI, Jago, ShopeePay, GoPay, LinkAja,
// Klik Indomaret, Alfagift, tunai) yang biasa muncul di notifikasi/struk.
func (p *OCRParser) detectWallets(text string, wallets []WalletCandidate) []walletMatch {
	lower := strings.ToLower(text)
	matches := make([]walletMatch, 0, len(wallets))
	seen := make(map[string]bool, len(wallets))

	for _, wallet := range wallets {
		name := strings.ToLower(strings.TrimSpace(wallet.Name))
		if name == "" || seen[wallet.ID] {
			continue
		}
		if index := keywordIndex(lower, name); index >= 0 {
			seen[wallet.ID] = true
			matches = append(matches, walletMatch{ID: wallet.ID, Name: wallet.Name, Pos: index})
		}
	}

	for _, pattern := range walletPatterns {
		location := pattern.re.FindStringIndex(lower)
		if location == nil {
			continue
		}
		for _, wallet := range wallets {
			if seen[wallet.ID] || !strings.Contains(strings.ToLower(wallet.Name), pattern.match) {
				continue
			}
			seen[wallet.ID] = true
			matches = append(matches, walletMatch{ID: wallet.ID, Name: wallet.Name, Pos: location[0]})
			break
		}
	}

	sort.SliceStable(matches, func(i, j int) bool { return matches[i].Pos < matches[j].Pos })
	return matches
}

// assignTransferWallets menentukan arah transfer dari pola teks
// "transfer ke <tujuan> dari <sumber>".
func assignTransferWallets(text string, matches []walletMatch) (*walletMatch, *walletMatch) {
	if len(matches) == 0 {
		return nil, nil
	}
	if len(matches) == 1 {
		return &matches[0], nil
	}

	lower := strings.ToLower(text)
	kePos := phrasePosition(lower, "transfer ke", " ke ")
	dariPos := phrasePosition(lower, " dari ")

	var source, target *walletMatch
	for index := range matches {
		match := &matches[index]
		if target == nil && kePos >= 0 && match.Pos > kePos {
			target = match
			continue
		}
		if source == nil && dariPos >= 0 && match.Pos > dariPos {
			source = match
		}
	}

	if source == nil {
		for index := range matches {
			if target != nil && matches[index].ID == target.ID {
				continue
			}
			source = &matches[index]
			break
		}
	}
	if source == nil {
		source = &matches[0]
	}
	if target == nil {
		for index := range matches {
			if matches[index].ID == source.ID {
				continue
			}
			target = &matches[index]
			break
		}
	}

	return source, target
}

func phrasePosition(text string, phrases ...string) int {
	best := -1
	for _, phrase := range phrases {
		index := strings.Index(text, phrase)
		if index < 0 {
			continue
		}
		if best < 0 || index < best {
			best = index
		}
	}

	return best
}

// keywordIndex mencari keyword utuh (bukan bagian dari kata lain), mis. "BLU"
// tidak boleh cocok dengan "BLUE" dan "CASH" tidak boleh cocok dengan "CASHBACK".
func keywordIndex(text, keyword string) int {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return -1
	}

	pattern := regexp.MustCompile(`(?i)(^|[^a-z0-9])` + regexp.QuoteMeta(keyword) + `([^a-z0-9]|$)`)
	location := pattern.FindStringIndex(text)
	if location == nil {
		return -1
	}

	return location[0]
}

var typeKeywords = []typeKeyword{
	{keyword: "transfer masuk", txType: TypeIncome},
	{keyword: "dana masuk", txType: TypeIncome},
	{keyword: "uang masuk", txType: TypeIncome},
	{keyword: "top up berhasil", txType: TypeIncome},
	{keyword: "topup berhasil", txType: TypeIncome},
	{keyword: "isi ulang", txType: TypeIncome},
	{keyword: "diterima", txType: TypeIncome},
	{keyword: "cashback", txType: TypeIncome},
	{keyword: "refund", txType: TypeIncome},
	{keyword: "pengembalian dana", txType: TypeIncome},
	{keyword: "kredit", txType: TypeIncome},
	{keyword: "gaji", txType: TypeIncome},
	{keyword: "transfer keluar", txType: TypeExpense},
	{keyword: "transfer ke", txType: TypeExpense},
	{keyword: "tarik tunai", txType: TypeExpense},
	{keyword: "penarikan", txType: TypeExpense},
	{keyword: "pembayaran", txType: TypeExpense},
	{keyword: "debit", txType: TypeExpense},
	{keyword: "keluar", txType: TypeExpense},
	{keyword: "qris", txType: TypeExpense},
	{keyword: "biaya", txType: TypeExpense},
}

func (p *OCRParser) detectType(text string) string {
	// "Kartu Kredit" adalah metode pembayaran, bukan penanda dana masuk.
	lower := strings.ReplaceAll(strings.ToLower(text), "kartu kredit", "")

	incomeScore, expenseScore := 0, 0
	for _, keyword := range typeKeywords {
		if !strings.Contains(lower, keyword.keyword) {
			continue
		}
		if keyword.txType == TypeIncome {
			incomeScore++
			continue
		}
		expenseScore++
	}

	if incomeScore > expenseScore {
		return TypeIncome
	}

	return TypeExpense
}

func containsKeyword(text, keyword string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(keyword))
}

// matchCategory mengambil rule pertama (priority DESC, urutan query sebagai
// tie-breaker) yang keyword-nya terkandung di teks dan tipe kategorinya cocok.
func (p *OCRParser) matchCategory(text string, rules []CategoryRuleCandidate, txType string) *CategoryRuleCandidate {
	ordered := make([]CategoryRuleCandidate, len(rules))
	copy(ordered, rules)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Priority > ordered[j].Priority })

	lower := strings.ToLower(text)
	for index := range ordered {
		rule := &ordered[index]
		keyword := strings.ToLower(strings.TrimSpace(rule.Keyword))
		if rule.CategoryID == "" || keyword == "" {
			continue
		}
		if txType != "" && rule.CategoryType != "" && rule.CategoryType != txType {
			continue
		}
		if strings.Contains(lower, keyword) {
			return rule
		}
	}

	return nil
}

var merchantSkipKeywords = []string{
	"transaksi berhasil", "transaksi sukses", "transaksi gagal",
	"pembayaran berhasil", "pembayaran sukses", "pembayaran gagal",
	"transfer berhasil", "transfer sukses", "top up berhasil", "topup berhasil",
	"bukti transaksi", "struk", "notifikasi", "berhasil", "gagal",
	"subtotal", "total", "saldo", "tanggal", "waktu", "nomor", "referensi",
}

var datePatternRe = regexp.MustCompile(`[0-9]{1,4}[/-][0-9]{1,2}[/-][0-9]{1,4}`)

// extractMerchant mencari nama merchant/toko: utamakan baris QRIS, lalu baris
// berprefix MERCHANT/TOKO/DI, dan terakhir baris teks pertama yang bukan header.
func (p *OCRParser) extractMerchant(text string, wallets []WalletCandidate) string {
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if index := strings.Index(lower, "qris"); index >= 0 {
			if candidate := cleanMerchantName(trimmed[index+len("qris"):]); isMerchantCandidate(candidate, wallets) {
				return candidate
			}
		}
	}

	for _, prefix := range []string{"merchant", "toko", "di"} {
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			lower := strings.ToLower(trimmed)
			if !strings.HasPrefix(lower, prefix) {
				continue
			}

			rest := trimmed[len(prefix):]
			if rest != "" && !strings.HasPrefix(rest, " ") && !strings.HasPrefix(rest, ":") && !strings.HasPrefix(rest, "-") {
				continue
			}

			if candidate := cleanMerchantName(rest); isMerchantCandidate(candidate, wallets) {
				return candidate
			}
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isMerchantCandidate(trimmed, wallets) {
			return trimmed
		}
	}

	return ""
}

func cleanMerchantName(raw string) string {
	return strings.TrimSpace(strings.Trim(raw, " :-|"))
}

func isMerchantCandidate(line string, wallets []WalletCandidate) bool {
	if len(line) < 3 {
		return false
	}

	lower := strings.ToLower(line)
	for _, keyword := range merchantSkipKeywords {
		if strings.Contains(lower, keyword) {
			return false
		}
	}
	if strings.Contains(lower, "rp") || strings.Contains(lower, "idr") {
		return false
	}
	if datePatternRe.MatchString(lower) {
		return false
	}
	for _, wallet := range wallets {
		name := strings.ToLower(strings.TrimSpace(wallet.Name))
		if name != "" && strings.Contains(lower, name) {
			return false
		}
	}

	return true
}


