package mail

import (
	"crypto/tls"
	"net"
	"net/smtp"
	"time"

	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/mail"
)

const connectTimeout = 5 * time.Second

// Deliver hands an email to the mail server. Tests replace it.
var Deliver = overSMTP

// overSMTP is used because the framework's sender has no timeout.
func overSMTP(from, to string, email *mail.Email) error {
	body, err := email.Bytes()
	if err != nil {
		return err
	}
	client, err := connect()
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(body); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	// The server has accepted the email, so a failed goodbye does not matter.
	_ = client.Quit()

	return nil
}

// connect returns a signed-in client whose whole conversation shares one deadline.
func connect() (*smtp.Client, error) {
	config := facades.Config()
	host, port := config.GetString("mail.host"), config.GetString("mail.port")
	address, secure := net.JoinHostPort(host, port), &tls.Config{ServerName: host}
	deadline := time.Now().Add(time.Duration(config.GetInt("mail.timeout")) * time.Second)
	dialer := &net.Dialer{Timeout: connectTimeout, Deadline: deadline}

	var connection net.Conn
	var err error
	if port == "465" {
		connection, err = tls.DialWithDialer(dialer, "tcp", address, secure)
	} else {
		connection, err = dialer.Dial("tcp", address)
	}
	if err != nil {
		return nil, err
	}
	if err := connection.SetDeadline(deadline); err != nil {
		_ = connection.Close()
		return nil, err
	}
	client, err := smtp.NewClient(connection, host)
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	if err := signIn(client, secure); err != nil {
		_ = client.Close()
		return nil, err
	}

	return client, nil
}

func signIn(client *smtp.Client, secure *tls.Config) error {
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(secure); err != nil {
			return err
		}
	}
	username := facades.Config().GetString("mail.username")
	if ok, _ := client.Extension("AUTH"); !ok || username == "" {
		return nil
	}

	return client.Auth(mail.LoginAuth(username, facades.Config().GetString("mail.password")))
}
