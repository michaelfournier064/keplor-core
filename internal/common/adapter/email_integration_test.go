package adapter

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"

	common "github.com/KeplorStudios/keplor-core/internal/common"
	"github.com/brianvoe/gofakeit/v7"
)

func startSMTP(t *testing.T, auth bool) (string, func()) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				r := bufio.NewReader(conn)
				io := func(s string) {
					if _, err := conn.Write([]byte(s)); err != nil {
						return
					}
				}
				io("220 local\r\n")
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					line = strings.TrimSpace(line)
					switch {
					case strings.HasPrefix(line, "EHLO"):
						if auth {
							io("250-localhost\r\n250-AUTH PLAIN\r\n250 OK\r\n")
						} else {
							io("250 localhost\r\n")
						}
					case strings.HasPrefix(line, "HELO"):
						io("250 localhost\r\n")
					case strings.HasPrefix(line, "AUTH PLAIN"):
						io("235 ok\r\n")
					case strings.HasPrefix(line, "MAIL FROM"):
						io("250 ok\r\n")
					case strings.HasPrefix(line, "RCPT TO"):
						io("250 ok\r\n")
					case strings.HasPrefix(line, "DATA"):
						io("354 send\r\n")
						for {
							l, err := r.ReadString('\n')
							if err != nil {
								return
							}
							if strings.TrimSpace(l) == "." {
								break
							}
						}
						io("250 ok\r\n")
					case strings.HasPrefix(line, "QUIT"):
						io("221 bye\r\n")
						return
					default:
						io("250 ok\r\n")
					}
				}
			}(conn)
		}
	}()
	return ln.Addr().String(), func() { ln.Close() }
}

func TestSMTPSender(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	addr, stop := startSMTP(t, true)
	defer stop()
	host, port, _ := net.SplitHostPort(addr)
	s := &common.SMTPSender{Host: host, Port: port, Username: "u", Password: "p", From: "from@test", Env: "stage"}
	if err := s.SendEmail("to@test", "sub", "body"); err != nil {
		t.Fatalf("send %v", err)
	}
	s.Env = "production"
	if err := s.SendEmail("to@test", "sub", "body"); err == nil {
		t.Fatal("expected error")
	}
}
