package tests

import (
	"bufio"
	"io"
	"mime/quotedprintable"
	"net"
	"strings"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/mail"
)

// smtpServer accepts one email and returns what it received.
func smtpServer(t *testing.T) (port int, received <-chan string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	check(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	result := make(chan string, 1)

	go func() {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = connection.Close() }()
		reader, transcript := bufio.NewReader(connection), strings.Builder{}
		say := func(line string) { _, _ = io.WriteString(connection, line+"\r\n") }

		say("220 test")
		for inData := false; ; {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			transcript.WriteString(line)
			switch command := strings.ToUpper(strings.TrimSpace(line)); {
			case inData && command == ".":
				inData = false
				say("250 ok")
			case inData:
			case strings.HasPrefix(command, "EHLO"):
				say("250-test")
				say("250 AUTH LOGIN")
			case strings.HasPrefix(command, "AUTH"):
				say("235 ok")
			case command == "DATA":
				inData = true
				say("354 go on")
			case command == "QUIT":
				say("221 bye")
				result <- transcript.String()
				return
			default:
				say("250 ok")
			}
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port, result
}

func TestMailIsDelivered(t *testing.T) {
	fresh(t)
	port, received := smtpServer(t)
	facades.Mail().Fake().Reset()
	facades.Config().Add("mail.port", port)
	t.Cleanup(func() { facades.Mail().Fake() })

	link := appURL + `/reset-password/abc?email=ana%40example.test`
	check(t, mail.ResetPassword("ana@example.test", link).Send(t.Context()))

	transcript := <-received
	text, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(transcript)))
	check(t, err)
	for _, want := range []string{
		"RCPT TO:<ana@example.test>", "Subject: Reset Password Notification", "text/plain", "text/html",
		`href="` + link + `"`, "This password reset link will expire in 60 minutes.",
	} {
		if !strings.Contains(string(text), want) && !strings.Contains(transcript, want) {
			t.Errorf("the email lacks %q", want)
		}
	}
	if t.Failed() {
		t.Log(string(text))
	}
}
