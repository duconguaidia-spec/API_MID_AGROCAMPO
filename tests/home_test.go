package test

import (
	"API_MID_AGROCAMPO/models"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
)

func TestHomeSeparaConteosDeForosYNoticias(t *testing.T) {
	totalForos, totalNoticias, totalCombinado := 1, 2, 3
	casos := []struct {
		nombre         string
		noDisponible   string
		foros          *int
		noticias       *int
		totalCombinado *int
	}{
		{"ambos disponibles", "", &totalForos, &totalNoticias, &totalCombinado},
		{"foros no disponibles", "/foros", nil, &totalNoticias, nil},
		{"noticias no disponibles", "/noticias", &totalForos, nil, nil},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			crud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == caso.noDisponible {
					http.Error(w, "servicio no disponible", http.StatusServiceUnavailable)
					return
				}
				switch r.URL.Path {
				case "/foros":
					fmt.Fprint(w, `{"data":[{"activo":true},{"activo":false}]}`)
				case "/noticias":
					if r.URL.Query().Get("query") != "Estado:publicada,AccesoLimitado:false" {
						t.Error("la consulta debe filtrar noticias publicadas y públicas")
					}
					fmt.Fprint(w, `[{"publicada_en":"2026-11-01"},{"publicada_en":"2026-11-02"},{"publicada_en":null}]`)
				case "/veterinarias", "/solicitudes":
					fmt.Fprint(w, `[]`)
				case "/cuenta/contar-productores":
					fmt.Fprint(w, `{"success":true,"data":0}`)
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(crud.Close)
			for clave, ruta := range map[string]string{
				"url_foros": "/foros", "url_noticias": "/noticias",
				"url_veterinarias": "/veterinarias", "url_solicitudes": "/solicitudes",
				"crud_usuarios": "",
			} {
				anterior, _ := beego.AppConfig.String(clave)
				beego.AppConfig.Set(clave, crud.URL+ruta)
				t.Cleanup(func() { beego.AppConfig.Set(clave, anterior) })
			}

			respuesta := httptest.NewRecorder()
			peticion := httptest.NewRequest(http.MethodGet, "/api/v1/home", nil)
			beego.BeeApp.Handlers.ServeHTTP(respuesta, peticion)
			var resumen models.HomeResponse
			if err := json.Unmarshal(respuesta.Body.Bytes(), &resumen); respuesta.Code != http.StatusOK || err != nil {
				t.Fatalf("respuesta inválida (%d): %s", respuesta.Code, respuesta.Body)
			}
			obtenidos := [3]*int{resumen.Contadores.Foros, resumen.Contadores.Noticias, resumen.Contadores.ForosNoticias}
			esperados := [3]*int{caso.foros, caso.noticias, caso.totalCombinado}
			if !reflect.DeepEqual(obtenidos, esperados) {
				t.Fatalf("conteos inesperados: %s", respuesta.Body)
			}
		})
	}
}
