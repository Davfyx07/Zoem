package zoem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile crea root/rel con body, creando los directorios intermedios.
func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	if strings.HasPrefix(rel, "zoem/") && strings.HasSuffix(rel, ".md") && !strings.HasPrefix(body, "---\n") {
		body = "---\n" + body + "---\n" // los artefactos .md llevan bloque de propiedades
	}
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

var longType = map[string]string{"FUN": "Funcional", "NFR": "No Funcional", "INT": "Interfaz"}

// validReq devuelve un requisito completo y válido para el estado dado.
func validReq(id, status string) string {
	version := "1.0"
	if status == "Borrador" {
		version = "0.1"
	}
	prefix := strings.Split(id, "-")[1]
	return fmt.Sprintf(`---
id: %s
tipo: %s
titulo: Requisito %s
version: "%s"
fecha: "2026-12-04"
estado: %s
declaracion: Cuando el usuario envíe el formulario, el Sistema deberá guardarlo.
prioridad: Must Have
verificacion: Prueba
---
`, id, longType[prefix], id, version, status)
}

// validTC devuelve un caso de prueba completo y válido.
func validTC(id, req string, automated bool, file string) string {
	return fmt.Sprintf(`---
id: %s
requisito: %s
titulo: Caso %s
nivel: Sistema
tipo: Funcional
prioridad: Alta
esperado: ok
automatizada: %t
archivo: "%s"
---
`, id, req, id, automated, file)
}
