package test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
)

func TestGestionNoticiasRequiereAdministrador(t *testing.T) {
	usuario := iniciarSesionPrueba(t, "usuario")
	veterinario := iniciarSesionPrueba(t, "veterinario")
	const ruta = "/api/v1/modulos/noticias/12"
	for _, metodo := range []string{http.MethodPut, http.MethodDelete} {
		pedir(t, metodo, ruta, "", http.StatusUnauthorized)
		pedir(t, metodo, ruta, "", http.StatusForbidden, usuario)
		pedir(t, metodo, ruta, "", http.StatusForbidden, veterinario)
	}
}

func TestGestionNoticiasUsaCrudInterno(t *testing.T) {
	admin := iniciarSesionPrueba(t, "administrador")
	const ruta = "/api/v1/modulos/noticias/12"
	noticias := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/noticias/12" {
			t.Errorf("ruta inesperada en el CRUD de noticias: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet && r.Header.Get("X-Agrocampo-Interno") != claveEdicionPrueba {
			t.Error("falta la clave interna en la petición")
		}
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, `{"success":true,"data":{"id":12,"estado":"publicada"}}`)
		case http.MethodPatch:
			var datos map[string]string
			if err := json.NewDecoder(r.Body).Decode(&datos); err != nil || datos["titulo"] != "Actualizada" {
				t.Errorf("datos inesperados en la edición: %v", datos)
			}
			fmt.Fprint(w, `{"success":true,"data":{"id":12,"titulo":"Actualizada"}}`)
		case http.MethodDelete:
			if r.ContentLength != 0 {
				t.Error("la eliminación debe funcionar sin cuerpo")
			}
			fmt.Fprint(w, `{"success":true,"status":200,"id":12}`)
		default:
			t.Errorf("método inesperado en el CRUD de noticias: %s", r.Method)
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(noticias.Close)
	anterior, _ := beego.AppConfig.String("crud_noticias")
	beego.AppConfig.Set("crud_noticias", noticias.URL)
	t.Cleanup(func() { beego.AppConfig.Set("crud_noticias", anterior) })

	pedir(t, http.MethodGet, ruta, "", http.StatusOK)
	pedir(t, http.MethodPut, "/api/v1/modulos/noticias/0", "", http.StatusBadRequest, admin)
	respuesta := pedir(t, http.MethodPut, ruta, `{"titulo":"Actualizada","resumen":"Resumen"}`, http.StatusOK, admin)
	if respuesta["data"].(map[string]interface{})["titulo"] != "Actualizada" {
		t.Fatalf("la MID no devolvió la noticia editada: %v", respuesta)
	}
	pedir(t, http.MethodDelete, ruta, "", http.StatusOK, admin)
}
