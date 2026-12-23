package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/mailtest"
)

func certificate(t *testing.T) (*tls.Config, *x509.CertPool) {
	t.Helper()
	site := httptest.NewTLSServer(nil)
	t.Cleanup(site.Close)
	roots := x509.NewCertPool()
	roots.AddCert(site.Certificate())
	return &tls.Config{Certificates: site.TLS.Certificates}, roots
}

func TestSendEncryptsTheConnectionBeforeSigningIn(t *testing.T) {
	config, roots := certificate(t)
	server := mailtest.NewServer(t, config)
	account := Account{Server: server.Address, Address: mailtest.Address, Password: mailtest.Password, roots: roots}
	if err := account.Send(t.Context(), Message{To: "reader@example.com", Subject: "News", HTML: "<p>Hello</p>"}); err != nil {
		t.Fatal(err)
	}
	messages := server.Messages()
	if len(messages) != 1 || !server.Encrypted() {
		t.Fatalf("got %d messages, encrypted %v", len(messages), server.Encrypted())
	}
	if received := mailtest.Read(t, messages[0]); received.HTML != "<p>Hello</p>" {
		t.Errorf("got %q", received.HTML)
	}
}

func TestSendKeepsThePasswordFromAnUntrustedServer(t *testing.T) {
	config, _ := certificate(t)
	server := mailtest.NewServer(t, config)
	account := Account{Server: server.Address, Address: mailtest.Address, Password: mailtest.Password}
	var untrusted *tls.CertificateVerificationError
	if err := account.Send(t.Context(), Message{To: "reader@example.com"}); !errors.As(err, &untrusted) {
		t.Errorf("got %v, want a certificate error", err)
	}
	if server.SignIns() != 0 {
		t.Error("the password was sent")
	}
}

func TestSendReportsAWrongPasswordWithoutShowingIt(t *testing.T) {
	server := mailtest.NewServer(t, nil)
	account := Account{Server: server.Address, Address: mailtest.Address, Password: "wrong-secret"}
	err := account.Send(t.Context(), Message{To: "reader@example.com"})
	if err == nil || !strings.Contains(err.Error(), "sign in: 535") || strings.Contains(err.Error(), "wrong-secret") {
		t.Errorf("got %v", err)
	}
}

func TestSendStopsWhenCanceled(t *testing.T) {
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if err := (Account{Server: silent.Addr().String()}).Send(ctx, Message{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}
