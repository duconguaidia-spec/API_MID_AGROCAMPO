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
	const usuarioToken, adminToken, veterinarioToken = "sesion-soporte-usuario", "sesion-soporte-admin", "sesion-soporte-veterinario"
	for token, usuario := range map[string]cuentaSesion{
		usuarioToken:     {ID: 7, Rol: "usuario"},
		adminToken:       {ID: 9, Rol: "administrador"},
		veterinarioToken: {ID: 8, Rol: "veterinario"},
	} {
		sesiones.Lock()
		sesiones.datos[token] = sesion{usuario: usuario, vence: time.Now().Add(time.Minute)}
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
	pedir("tickets", `{"tipo":"queja","descripcion":"Reporte de una veterinaria"}`, veterinarioToken, http.StatusCreated)
	pedir("tickets", `{"descripcion":"Incidencia previa"}`, usuarioToken, http.StatusCreated)

	esperadas := []llamada{
		{"/v1/preguntafrecuente/", map[string]interface{}{"pregunta": "¿Cómo consulto mi perfil?", "respuesta": "Abre el menú de usuario.", "activo": true}},
		{"/v1/tickets/", map[string]interface{}{"usuario_id": float64(7), "asunto": "Derecho de petición", "descripcion": "Detalle"}},
		{"/v1/tickets/", map[string]interface{}{"usuario_id": float64(8), "asunto": "Queja", "descripcion": "Reporte de una veterinaria"}},
		{"/v1/tickets/", map[string]interface{}{"usuario_id": float64(7), "asunto": "Incidencia desde AgroCampo", "descripcion": "Incidencia previa"}},
	}
	if !reflect.DeepEqual(llamadas, esperadas) {
		t.Errorf("peticiones enviadas = %#v; esperadas %#v", llamadas, esperadas)
	}
}

func TestBandejaDeSoporteSoloParaAdministradores(t *testing.T) {
	const clave = "clave-interna-de-prueba-para-soporte"
	for _, rol := range []string{"administrador", "usuario", "veterinario"} {
		token := "bandeja-" + rol
		sesiones.Lock()
		sesiones.datos[token] = sesion{usuario: cuentaSesion{ID: 7, Rol: rol}, vence: time.Now().Add(time.Minute)}
		sesiones.Unlock()
		t.Cleanup(func() {
			sesiones.Lock()
			delete(sesiones.datos, token)
			sesiones.Unlock()
		})
	}
	for nombre, valor := range map[string]string{
		"crud_soporte": "http://soporte.invalid/v1", "clave_crud_usuarios": clave,
	} {
		anterior, _ := beego.AppConfig.String(nombre)
		if err := beego.AppConfig.Set(nombre, valor); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { beego.AppConfig.Set(nombre, anterior) })
	}

	const listado = `{"tickets":[{"id":42,"usuario_id":7,"asunto":"Queja","descripcion":"Detalle del reporte"}],"siguiente_antes_de":null}`
	var llamadas int
	clienteAnterior := clienteEdicionInterna
	clienteEdicionInterna = &http.Client{Transport: transporteSoportePrueba(func(r *http.Request) (*http.Response, error) {
		llamadas++
		if r.Method != http.MethodGet || r.URL.Path != "/v1/tickets/" || r.URL.RawQuery != "antes_de=50" {
			t.Errorf("petición inesperada: %s %s", r.Method, r.URL.RequestURI())
		}
		if r.Header.Get("X-Agrocampo-Interno") != clave || r.Header.Get("Cookie") != "" {
			t.Error("la consulta debe usar solo la credencial interna")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"success":true,"data":` + listado + `}`)),
		}, nil
	})}
	t.Cleanup(func() { clienteEdicionInterna = clienteAnterior })

	casos := []struct {
		rol, ruta, id string
		estado        int
	}{
		{"", "/tickets", "", http.StatusUnauthorized},
		{"usuario", "/tickets", "", http.StatusForbidden},
		{"veterinario", "/tickets", "", http.StatusForbidden},
		{"administrador", "/tickets/42", "42", http.StatusMethodNotAllowed},
		{"administrador", "/tickets?antes_de=-1", "", http.StatusBadRequest},
		{"administrador", "/tickets?antes_de=50", "", http.StatusOK},
	}
	for _, caso := range casos {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/modulos"+caso.ruta, nil)
		if caso.rol != "" {
			r.AddCookie(&http.Cookie{Name: nombreSesion, Value: "bandeja-" + caso.rol})
		}
		w := httptest.NewRecorder()
		ctx := beecontext.NewContext()
		ctx.Reset(w, r)
		ctx.Input.SetParam(":recurso", "tickets")
		ctx.Input.SetParam(":id", caso.id)
		c := &ModulosController{}
		c.Init(ctx, "ModulosController", "Operar", c)
		c.Operar()
		if w.Code != caso.estado {
			t.Errorf("rol %q, ruta %s: esperaba %d, recibió %d: %s", caso.rol, caso.ruta, caso.estado, w.Code, w.Body)
		}
		if caso.estado == http.StatusOK && (!strings.Contains(w.Body.String(), listado) || w.Header().Get("Cache-Control") != "private, no-store") {
			t.Error("la respuesta autorizada debe incluir la página de reportes y evitar caché")
		}
	}
	if llamadas != 1 {
		t.Errorf("solo la petición autorizada y válida debe llegar a Soporte, llegaron %d", llamadas)
	}
}
