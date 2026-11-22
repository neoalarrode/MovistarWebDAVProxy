package sapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"movistar-webdav-proxy/internal/carril"
)

// Con todos los turnos de la API ocupados (p. ej. por subidas), una petición del
// carril de descargas no espera; una normal sí.
func TestCarrilDescargasNoEsperaTurnoDeLaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	c := &Client{httpClient: srv.Client(), sapiSem: make(chan struct{}, 1)}
	c.sapiSem <- struct{}{} // turno ocupado

	hecho := make(chan error, 1)
	go func() {
		req, _ := http.NewRequestWithContext(carril.Descarga(context.Background()), "GET", srv.URL+"/x", nil)
		resp, err := c.DoRequest(req)
		if err == nil {
			resp.Body.Close()
		}
		hecho <- err
	}()
	select {
	case err := <-hecho:
		if err != nil {
			t.Fatalf("la descarga falló: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("la descarga esperó al turno de la API ocupado")
	}

	normal := make(chan struct{})
	go func() {
		req, _ := http.NewRequest("GET", srv.URL+"/y", nil)
		if resp, err := c.DoRequest(req); err == nil {
			resp.Body.Close()
		}
		close(normal)
	}()
	select {
	case <-normal:
		t.Fatal("una petición normal no debía pasar con el turno ocupado")
	case <-time.After(300 * time.Millisecond):
	}
	<-c.sapiSem
	<-normal
}
