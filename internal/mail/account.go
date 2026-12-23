package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/smtp"
	"time"
)

const sendTimeout = 2 * time.Minute

type Account struct {
	Server   string
	Address  string
	Password string
	roots    *x509.CertPool
}

func (a Account) Send(ctx context.Context, message Message) error {
	content, err := message.encode(a.Address, time.Now())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", a.Server)
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	err = a.deliver(conn, message.To, content)
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func (a Account) deliver(conn net.Conn, to string, content []byte) error {
	defer conn.Close()
	host, _, err := net.SplitHostPort(a.Server)
	if err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	if encrypted, _ := client.Extension("STARTTLS"); encrypted {
		if err := client.StartTLS(&tls.Config{ServerName: host, RootCAs: a.roots}); err != nil {
			return err
		}
	}
	if err := client.Auth(smtp.PlainAuth("", a.Address, a.Password, host)); err != nil {
		return fmt.Errorf("sign in: %w", err)
	}
	if err := client.Mail(a.Address); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(content); err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}
	client.Quit()
	return nil
}
