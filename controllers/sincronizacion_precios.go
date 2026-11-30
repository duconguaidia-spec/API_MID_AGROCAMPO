package controllers

import (
	"mime"
	"net/http"
)

func (c *ModulosController) SincronizarPrecios() {
	usuario, identificado := sesionActual(c.Ctx.Request)
	if !identificado {
		c.responder(http.StatusUnauthorized, nil, "Inicia sesión para continuar.")
		return
	}
	if usuario.Rol != "administrador" {
		c.responder(http.StatusForbidden, nil, "Solo un administrador puede sincronizar los precios.")
		return
	}
	tipo, _, _ := mime.ParseMediaType(c.Ctx.Request.Header.Get("Content-Type"))
	if tipo != "application/json" {
		c.responder(http.StatusUnsupportedMediaType, nil, "La solicitud debe usar application/json.")
		return
	}

	respuesta, estado, err := peticionModulo(c.Ctx.Request, "crud_agropecuario", rutaSincronizacion, http.MethodPost, nil)
	switch {
	case err == nil && estado == http.StatusOK && respuesta.Success:
		c.responder(http.StatusOK, map[string]string{"detalle": respuesta.Message}, "")
	case err == nil && estado == http.StatusConflict:
		c.responder(http.StatusConflict, nil, respuesta.Message)
	default:
		c.responder(http.StatusBadGateway, nil, "No fue posible completar la sincronización con Subacasanare. Vuelve a consultar la última carga.")
	}
}
