package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type GmailService struct {
	Service *gmail.Service
}

// Crea y configura us cliente autenticado para utlizar Gmail

func NewGmailService() (*GmailService, error) {

	ctx := context.Background()

	// Definicion de credentials
	credentialsPath := "credentials/credentials.json"

	// Leer archivo credentials
	credentials, err := os.ReadFile(credentialsPath)

	if err != nil {
		return nil, fmt.Errorf(
			"No fue posible leer las credenciales.json %w", err,
		)
	}

	// Crear configuracion de Oauth utilizado para las credenciales

	config, err := google.ConfigFromJSON(
		credentials,
		gmail.GmailSendScope,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"No fue posible configurar OAuth 2.0: %w", err,
		)
	}

	token, err := tokenFromFile("token/token.json")
	if err != nil {
		return nil, fmt.Errorf("no se pudo cargar token/token.json: %w", err)
	}
	client := config.Client(ctx, token)
	client.Timeout = 12 * time.Second

	// Crear el servicio gmail utilizando el cliente http

	service, err := gmail.NewService(
		ctx,
		option.WithHTTPClient(client),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"No fue posible crear el servicio Gmail: %w", err,
		)
	}

	return &GmailService{
		Service: service,
	}, nil
}

// funcion de lectura de token desde el json
func tokenFromFile(path string) (*oauth2.Token, error) {
	file, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer file.Close()
	token := &oauth2.Token{}

	err = json.NewDecoder(file).Decode(token)
	if err != nil {
		return nil, fmt.Errorf(
			"No fue posible leer el token.json: %w:", err,
		)
	}

	return token, nil
}

// sendEmail metodo que envia correo

// Parametros
// Destinatario
// Asunto
// Cuerpo del correo

// Retotna:
// ID del mensaje generado en gmail
// error en caso de que falle

func (g *GmailService) SendEmail(
	destinatario string,
	asunto string,
	cuerpo string,
) (string, error) {

	if strings.TrimSpace(destinatario) == "" {
		return "", fmt.Errorf(
			"El destinatario es obligatorio",
		)
	}
	if strings.TrimSpace(asunto) == "" {
		return "", fmt.Errorf(
			"El asunto es obligatorio",
		)
	}

	// Crear el mensaje MIME
	mensajeMIME := strings.Join([]string{
		"To: " + destinatario,
		"Subject: " + asunto,
		"Content-Type: text/plain; charset=\"UTF-8\"",
		"MIME-Version: 1.0",
		"",
		cuerpo,
	}, "\r\n")

	mensajeCodificado := base64.RawURLEncoding.EncodeToString([]byte(mensajeMIME))

	mensaje := &gmail.Message{
		Raw: mensajeCodificado,
	}

	respuesta, err := g.Service.Users.Messages.Send(
		"me",
		mensaje,
	).Do()

	if err != nil {
		return "", fmt.Errorf(
			"No fue posible enviar el correo po Gmail: %w",
			err,
		)
	}

	if respuesta == nil || respuesta.Id == "" {
		return "", fmt.Errorf(
			"Gmail API no retorno el ID del mensaje enviado",
		)
	}

	return respuesta.Id, nil

}

func (g *GmailService) SendEmailConAdjunto(
	destinatario string,
	asunto string,
	cuerpo string,
	nombreArchivo string,
	archivo []byte,
) (string, error) {
	var mensaje bytes.Buffer

	boundary := "FacturaBoundary123456789"

	fmt.Fprintf(
		&mensaje,
		"From: me\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: multipart/mixed; boundary=\"%s\"\r\n"+
			"\r\n",
		destinatario,
		asunto,
		boundary,
	)

	// Parte del texto

	fmt.Fprintf(
		&mensaje,
		"--%s\r\n"+
			"Content-Type: text/plain; charset=\"UTF-8\"\r\n"+
			"Content-Transfer-Encoding: 8bit\r\n"+
			"\r\n"+
			"%s\r\n",
		boundary,
		cuerpo,
	)

	// Parte PDF
	fmt.Fprintf(
		&mensaje,
		"--%s\r\n"+
			"Content-Type: application/pdf; name=\"%s\"\r\n"+
			"Content-Disposition: attachment; filename=\"%s\"\r\n"+
			"Content-Transfer-Encoding: base64\r\n"+
			"\r\n",
		boundary,
		nombreArchivo,
		nombreArchivo,
	)

	pdfBase64 := base64.StdEncoding.EncodeToString(archivo)

	//Escribir base64 en lineas de 76 caracteres
	for i := 0; i < len(pdfBase64); i += 76 {
		fin := i + 76

		if fin > len(pdfBase64) {
			fin = len(pdfBase64)
		}
		mensaje.WriteString(pdfBase64[i:fin])
		mensaje.WriteString("\r\n")
	}

	fmt.Fprintf(&mensaje, "--%s--\r\n", boundary)

	raw := base64.URLEncoding.EncodeToString(mensaje.Bytes())

	msg := &gmail.Message{Raw: raw}

	resultado, err := g.Service.Users.Messages.Send("me", msg).Do()

	if err != nil {
		return "", err
	}
	return resultado.Id, nil
}
