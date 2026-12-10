package services

import (
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"
)

func PrepararEnvioCorreo() (func(string, string, string) error, error) {
	remitente := strings.TrimSpace(os.Getenv("AGROCAMPO_GMAIL_CORREO"))
	clave := strings.Join(strings.Fields(os.Getenv("AGROCAMPO_GMAIL_CLAVE_APP")), "")
	if remitente == "" && clave == "" {
		gmail, err := NewGmailService()
		if err != nil {
			return nil, err
		}
		return func(destino, asunto, cuerpo string) error {
			_, err := gmail.SendEmail(destino, mime.QEncoding.Encode("UTF-8", asunto), cuerpo)
			return err
		}, nil
	}
	direccion, err := mail.ParseAddress(remitente)
	if err != nil || direccion.Address != remitente || len(clave) != 16 {
		return nil, fmt.Errorf("configura el correo remitente y la contraseña de aplicación de Gmail")
	}
	return func(destino, asunto, cuerpo string) error {
		return enviarGmailSMTP(remitente, clave, destino, asunto, cuerpo)
	}, nil
}

func enviarGmailSMTP(remitente, clave, destino, asunto, cuerpo string) error {
	const servidor = "smtp.gmail.com"
	vencimiento := time.Now().Add(12 * time.Second)
	conexion, err := net.DialTimeout("tcp", servidor+":587", 12*time.Second)
	if err != nil {
		return err
	}
	defer conexion.Close()
	if err := conexion.SetDeadline(vencimiento); err != nil {
		return err
	}
	cliente, err := smtp.NewClient(conexion, servidor)
	if err != nil {
		return err
	}
	defer cliente.Close()
	if err := cliente.StartTLS(&tls.Config{ServerName: servidor, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if err := cliente.Auth(smtp.PlainAuth("", remitente, clave, servidor)); err != nil {
		return err
	}
	if err := cliente.Mail(remitente); err != nil {
		return err
	}
	if err := cliente.Rcpt(destino); err != nil {
		return err
	}
	datos, err := cliente.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(datos, "From: AgroCampo <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s",
		remitente, destino, mime.QEncoding.Encode("UTF-8", asunto), cuerpo)
	if err != nil {
		return err
	}
	return datos.Close()
}
