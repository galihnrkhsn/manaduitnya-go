package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"html"
	"log"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Config adalah konfigurasi SMTP. Jika Host kosong, mailer berjalan dalam mode
// development: email tidak dikirim dan tautan verifikasi hanya ditulis ke log server.
type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	FromName string
}

type SMTPMailer struct {
	cfg Config
}

func New(cfg Config) *SMTPMailer {
	if cfg.Port <= 0 {
		cfg.Port = 587
	}
	if cfg.From == "" {
		cfg.From = cfg.Username
	}

	return &SMTPMailer{cfg: cfg}
}

func (m *SMTPMailer) Enabled() bool {
	return strings.TrimSpace(m.cfg.Host) != ""
}

// SendVerificationEmail mengirim email berisi tautan konfirmasi pendaftaran.
func (m *SMTPMailer) SendVerificationEmail(ctx context.Context, to, name, link string, expiresAt time.Time) error {
	subject := "Konfirmasi Email Akun Manaduitnya"
	expiredAt := expiresAt.Format("02 Jan 2006 15:04 MST")

	textBody := fmt.Sprintf(`Halo %s,

Terima kasih sudah mendaftar di Manaduitnya.
Buka tautan berikut untuk mengonfirmasi alamat email Anda:

%s

Tautan ini berlaku sampai %s. Jika Anda tidak merasa mendaftar, abaikan email ini.

Salam,
Tim Manaduitnya`, name, link, expiredAt)

	htmlBody := fmt.Sprintf(`<p>Halo <strong>%s</strong>,</p>
<p>Terima kasih sudah mendaftar di <strong>Manaduitnya</strong>.</p>
<p>Klik tombol berikut untuk mengonfirmasi alamat email Anda:</p>
<p><a href="%s" style="display:inline-block;padding:12px 20px;background:#2563eb;color:#ffffff;border-radius:6px;text-decoration:none;">Konfirmasi Email</a></p>
<p>Atau buka tautan ini: <a href="%s">%s</a></p>
<p>Tautan ini berlaku sampai %s. Jika Anda tidak merasa mendaftar, abaikan email ini.</p>
<p>Salam,<br/>Tim Manaduitnya</p>`,
		html.EscapeString(name), link, link, link, expiredAt)

	if !m.Enabled() {
		log.Printf("[email] SMTP belum dikonfigurasi, link verifikasi untuk %s: %s", to, link)
		return nil
	}

	return m.send(ctx, to, subject, textBody, htmlBody)
}

func (m *SMTPMailer) send(ctx context.Context, to, subject, textBody, htmlBody string) error {
	addr := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	tlsConfig := &tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12}
	dialer := &net.Dialer{Timeout: 10 * time.Second}

	var (
		conn net.Conn
		err  error
	)
	if m.cfg.Port == 465 {
		// Port 465 memakai TLS implisit, port lain memakai STARTTLS.
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, tlsConfig)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("gagal terhubung ke server SMTP %s: %w", addr, err)
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	client, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		return fmt.Errorf("gagal membuat koneksi SMTP: %w", err)
	}
	defer client.Close()

	if m.cfg.Port != 465 {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("gagal STARTTLS: %w", err)
			}
		}
	}

	if m.cfg.Username != "" {
		if ok, _ := client.Extension("AUTH"); ok {
			auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("autentikasi SMTP gagal: %w", err)
			}
		}
	}

	if err := client.Mail(m.cfg.From); err != nil {
		return fmt.Errorf("SMTP MAIL FROM gagal: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("SMTP RCPT TO gagal: %w", err)
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA gagal: %w", err)
	}
	if _, err := wc.Write(m.buildMessage(to, subject, textBody, htmlBody)); err != nil {
		_ = wc.Close()
		return fmt.Errorf("gagal mengirim isi email: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("gagal menutup isi email: %w", err)
	}

	return client.Quit()
}

func (m *SMTPMailer) buildMessage(to, subject, textBody, htmlBody string) []byte {
	boundary := "manaduitnya-" + strconv.FormatInt(time.Now().UnixNano(), 10)

	from := m.cfg.From
	if m.cfg.FromName != "" {
		from = fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", m.cfg.FromName), m.cfg.From)
	}

	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")

	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(textBody + "\r\n")

	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(htmlBody + "\r\n")

	b.WriteString("--" + boundary + "--\r\n")

	return []byte(b.String())
}
