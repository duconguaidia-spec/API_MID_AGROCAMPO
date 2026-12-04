package controllers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	beecontext "github.com/beego/beego/v2/server/web/context"
)

type transporteSoportePrueba func(*http.Request) (*http.Response, error)

func (f transporteSoportePrueba) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestPublicacionDePreguntasYTipoDeSolicitud(t *testing.T) {
	const usuarioToken, adminToken = "sesion-soporte-usuario", "sesion-soporte-admin"
	for token, rol := range map[string]string{usuarioToken: "usuario", adminToken: "administrador"} {
		sesiones.Lock()
		sesiones.datos[token] = sesion{usuario: cuentaSesion{ID: 7, Rol: rol}, vence: time.Now().Add(time.Minute)}
		sesiones.Unlock()
		t.Cleanup(func() {
			sesiones.Lock()
			delete(sesiones.datos, token)
			sesiones.Unlock()
		})
	}

	type llamada struct {
		ruta  string
		datos map[string]interface{}
	}
	var llamadas []llamada
	clienteAnterior := clienteModulos
	clienteModulos = &http.Client{Transport: transporteSoportePrueba(func(r *http.Request) (*http.Response, error) {
		var datos map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&datos); err != nil || r.Method != http.MethodPost {
			t.Errorf("petición inesperada a soporte: %s %s, %v", r.Method, r.URL.Path, err)
		}
		llamadas = append(llamadas, llamada{r.URL.Path, datos})
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(strings.NewReader(`{"success":true,"data":{"id":42}}`)),
		}, nil
	})}
	t.Cleanup(func() { clienteModulos = clienteAnterior })
	anterior, _ := beego.AppConfig.String("crud_soporte")
	if err := beego.AppConfig.Set("crud_soporte", "http://soporte.invalid/v1"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { beego.AppConfig.Set("crud_soporte", anterior) })

	pedir := func(recurso, cuerpo, token string, estado int) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/modulos/"+recurso, strings.NewReader(cuerpo))
		if token != "" {
			r.AddCookie(&http.Cookie{Name: nombreSesion, Value: token})
		}
		w := httptest.NewRecorder()
		ctx := beecontext.NewContext()
		ctx.Reset(w, r)
		ctx.Input.SetParam(":recurso", recurso)
		ctx.Input.RequestBody = []byte(cuerpo)
		c := &ModulosController{}
		c.Init(ctx, "ModulosController", "Operar", c)
		c.Operar()
		if w.Code != estado {
			t.Fatalf("%s: esperaba %d, recibió %d: %s", recurso, estado, w.Code, w.Body)
		}
		if estado == http.StatusCreated {
			var respuesta struct{ Data struct{ ID int } }
			if err := json.Unmarshal(w.Body.Bytes(), &respuesta); err != nil || respuesta.Data.ID != 42 {
				t.Errorf("%s: no se devolvió el ID guardado: %s", recurso, w.Body)
			}
		}
	}

	const nueva = `{"pregunta":" ¿Cómo consulto mi perfil? ","respuesta":" Abre el menú de usuario. ","activo":false,"categoria_id":50}`
	pedir("preguntas", nueva, "", http.StatusUnauthorized)
	pedir("preguntas", nueva, usuarioToken, http.StatusForbidden)
	pedir("preguntas", `{"pregunta":"¿Cómo consulto mi perfil?","respuesta":" "}`, adminToken, http.StatusBadRequest)
	pedir("tickets", `{"tipo":"inventado","descripcion":"Detalle"}`, usuarioToken, http.StatusBadRequest)
	pedir("preguntas", nueva, adminToken, http.StatusCreated)
	pedir("tickets", `{"tipo":"derecho_peticion","descripcion":"Detalle","usuario_id":43}`, usuarioToken, http.StatusCreated)
	pedir("tickets", `{"descripcion":"Incidencia previa"}`, usuarioToken, http.StatusCreated)

	esperadas := []llamada{
		{"/v1/preguntafrecuente/", map[string]interface{}{"pregunta": "¿Cómo consulto mi perfil?", "respuesta": "Abre el menú de usuario.", "activo": true}},
		{"/v1/tickets/", map[string]interface{}{"usuario_id": float64(7), "asunto": "Derecho de petición", "descripcion": "Detalle"}},
		{"/v1/tickets/", map[string]interface{}{"usuario_id": float64(7), "asunto": "Incidencia desde AgroCampo", "descripcion": "Incidencia previa"}},
	}
	if !reflect.DeepEqual(llamadas, esperadas) {
		t.Errorf("peticiones enviadas = %#v; esperadas %#v", llamadas, esperadas)
	}
}
