package mailtest

import (
	"crypto/tls"
	"encoding/base64"
	"net"
	"net/textproto"
	"strings"
	"sync"
	"testing"
)

const (
	Address  = "sender@example.com"
	Password = "app password"
)

type Server struct {
	Address   string
	tls       *tls.Config
	mu        sync.Mutex
	refused   string
	signIns   int
	encrypted bool
	messages  [][]byte
}

func NewServer(t *testing.T, tlsConfig *tls.Config) *Server {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{Address: listener.Addr().String(), tls: tlsConfig}
	var sessions sync.WaitGroup
	sessions.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			sessions.Go(func() { server.serve(conn) })
		}
	})
	t.Cleanup(func() {
		listener.Close()
		sessions.Wait()
	})
	return server
}

func (s *Server) Refuse(recipient string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refused = recipient
}

func (s *Server) SignIns() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.signIns
}

func (s *Server) Encrypted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.encrypted
}

func (s *Server) Messages() [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][]byte(nil), s.messages...)
}

func (s *Server) serve(conn net.Conn) {
	defer func() { conn.Close() }()
	text := textproto.NewConn(conn)
	text.PrintfLine("220 ready")
	credentials := base64.StdEncoding.EncodeToString([]byte("\x00" + Address + "\x00" + Password))
	encrypted := false
	for {
		line, err := text.ReadLine()
		if err != nil {
			return
		}
		verb, _, _ := strings.Cut(line, " ")
		switch verb {
		case "EHLO":
			text.PrintfLine("250-localhost")
			if s.tls != nil && !encrypted {
				text.PrintfLine("250-STARTTLS")
			}
			text.PrintfLine("250 AUTH PLAIN")
		case "STARTTLS":
			text.PrintfLine("220 go ahead")
			secure := tls.Server(conn, s.tls)
			if secure.Handshake() != nil {
				return
			}
			conn, text, encrypted = secure, textproto.NewConn(secure), true
		case "AUTH":
			s.mu.Lock()
			s.signIns++
			s.encrypted = encrypted
			s.mu.Unlock()
			if line != "AUTH PLAIN "+credentials {
				text.PrintfLine("535 wrong password")
				continue
			}
			text.PrintfLine("235 welcome")
		case "RCPT":
			s.mu.Lock()
			refused := s.refused != "" && strings.Contains(line, "<"+s.refused+">")
			s.mu.Unlock()
			if refused {
				text.PrintfLine("550 unknown recipient")
				continue
			}
			text.PrintfLine("250 ok")
		case "DATA":
			text.PrintfLine("354 go ahead")
			message, err := text.ReadDotBytes()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.messages = append(s.messages, message)
			s.mu.Unlock()
			text.PrintfLine("250 ok")
		case "QUIT":
			text.PrintfLine("221 bye")
			return
		default:
			text.PrintfLine("250 ok")
		}
	}
}
