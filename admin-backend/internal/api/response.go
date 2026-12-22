package api

import (
	"github.com/gin-gonic/gin"
)

// envelope es el envoltorio uniforme de todas las respuestas del backend:
// { ok, data, message } en éxito y { ok: false, errorCode, message } en error,
// de modo que el frontend consuma siempre la misma forma.
type envelope struct {
	OK        bool        `json:"ok"`
	Data      interface{} `json:"data"`
	ErrorCode string      `json:"errorCode,omitempty"`
	Message   string      `json:"message"`
}

// writeOK escribe una respuesta exitosa con el envoltorio uniforme.
func writeOK(c *gin.Context, statusCode int, data interface{}, message string) {
	c.JSON(statusCode, envelope{
		OK:      true,
		Data:    data,
		Message: message,
	})
}

// writeError escribe una respuesta de error con el envoltorio uniforme.
func writeError(c *gin.Context, statusCode int, errorCode, message string) {
	// Deja el errorCode y el mensaje disponibles para el middleware de auditoría
	// (si la ruta lo tiene montado); es inofensivo en rutas sin auditoría.
	setAuditError(c, errorCode)
	setAuditMessage(c, message)
	c.JSON(statusCode, envelope{
		OK:        false,
		ErrorCode: errorCode,
		Message:   message,
	})
}
