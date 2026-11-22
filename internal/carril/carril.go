// Package carril marca las peticiones que sirven una descarga (reproducción o
// lectura de un archivo) para que vayan por su propio carril: sin límite de
// concurrencia y sin compartir turnos con las subidas ni con el resto de llamadas
// a la API. Una subida masiva o un escaneo no deben retrasar una reproducción.
package carril

import "context"

type claveDescarga struct{}

// Descarga devuelve ctx marcado como petición de descarga.
func Descarga(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, claveDescarga{}, true)
}

// EsDescarga indica si ctx va por el carril de descargas.
func EsDescarga(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(claveDescarga{}).(bool)
	return v
}
