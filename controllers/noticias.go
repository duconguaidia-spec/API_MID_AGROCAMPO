package controllers

import (
	"net/http"
	"strconv"
)

func (c *ModulosController) GestionarNoticia() {
	usuario, identificado := sesionActual(c.Ctx.Request)
	if !identificado {
		c.responder(http.StatusUnauthorized, nil, "Inicia sesión para continuar")
		return
	}
	if usuario.Rol != "administrador" {
		c.responder(http.StatusForbidden, nil, "Solo los administradores pueden editar o eliminar noticias")
		return
	}
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.responder(http.StatusBadRequest, nil, "ID de noticia inválido")
		return
	}

	metodo := c.Ctx.Request.Method
	var cuerpo []byte
	if metodo == http.MethodPut {
		metodo = http.MethodPatch
		cuerpo = c.Ctx.Input.RequestBody
	}
	recurso := recursosModulo["noticias"]
	respuesta, status, err := peticionModulo(c.Ctx.Request, recurso.config, recurso.ruta+"/"+strconv.Itoa(id), metodo, cuerpo)
	switch {
	case err != nil || status >= http.StatusInternalServerError || status == http.StatusForbidden:
		c.responder(http.StatusBadGateway, nil, "No fue posible completar la operación en el servicio de noticias")
	case status >= http.StatusBadRequest && respuesta.Message != "":
		c.responder(status, nil, respuesta.Message)
	case status != http.StatusOK || !respuesta.Success:
		c.responder(http.StatusBadGateway, nil, "El servicio de noticias no confirmó la operación")
	case metodo == http.MethodPatch:
		if len(respuesta.Data) == 0 || string(respuesta.Data) == "null" {
			c.responder(http.StatusBadGateway, nil, "El servicio de noticias no devolvió los cambios")
			return
		}
		c.responder(http.StatusOK, respuesta.Data, "")
	default:
		c.responder(http.StatusOK, nil, "")
	}
}
