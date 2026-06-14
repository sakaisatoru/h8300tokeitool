package main

//~ 引用URL
//~ https://gist.github.com/chrisgillis/10888032

import (
	"fmt"
	//~ "log"
	"crypto/tls"
	"net"
	"net/mail"
	"net/smtp"
)

// SSL/TLS Email Example

func sendmail(mailto string, subj string, body string) error {
	//~ fmt.Printf("sendmain here.\n");
	from := mail.Address{"", "bme280@ss1200.lomo.jp"}
	to := mail.Address{"", mailto}

	// Setup headers
	headers := make(map[string]string)
	headers["From"] = from.String()
	headers["To"] = to.String()
	headers["Subject"] = subj

	// Setup message
	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body

	// Connect to the SMTP Server
	servername := "smtp.lolipop.jp:465"
	host, _, _ := net.SplitHostPort(servername)
	auth := smtp.PlainAuth("", "bme280@ss1200.lomo.jp", "HogeFugaPiyo_2023", host)

	// TLS config
	tlsconfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         host,
	}
	//~ fmt.Printf("dial now.\n");
	// Here is the key, you need to call tls.Dial instead of smtp.Dial
	// for smtp servers running on 465 that require an ssl connection
	// from the very beginning (no starttls)
	conn, err := tls.Dial("tcp", servername, tlsconfig)
	if err != nil {
		return err
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Quit()
	//~ fmt.Printf("Auth now.\n");
	// Auth
	if err = c.Auth(auth); err != nil {
		return err
	}
	//~ fmt.Printf("Mail now.\n");
	// To && From
	if err = c.Mail(from.Address); err != nil {
		return err
	}
	//~ fmt.Printf("Rcpt now.\n");
	if err = c.Rcpt(to.Address); err != nil {
		return err
	}
	//~ fmt.Printf("Data now.\n");
	// Data
	w, err := c.Data()
	if err != nil {
		return err
	}
	//~ fmt.Printf("Write now.\n");
	_, err = w.Write([]byte(message))
	if err != nil {
		return err
	}

	err = w.Close()
	if err != nil {
		return err
	}

	//~ c.Quit()
	return nil
}
