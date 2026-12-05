// Command zoem valida y gestiona los requisitos, casos de prueba y
// resultados de un proyecto que sigue el ciclo de Zoem.
package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `uso: zoem <comando> [opciones]

comandos:
  nuevo       crea un requisito, caso de prueba o defecto con el siguiente ID libre
  validar     comprueba esquema, catálogos, IDs y trazabilidad
  estado      muestra en qué fase está cada requisito y qué falta
  congelar    fija con hash las pruebas aprobadas
  resultados  ejecuta los tests y registra sus resultados
  exportar    genera el Excel profesional o el informe .md
  ayuda       muestra esta ayuda (también -h, --help)
`

type command func(args []string, stdout, stderr io.Writer) int

var commands = map[string]command{
	"nuevo":      cmdNuevo,
	"validar":    cmdValidar,
	"estado":     cmdEstado,
	"congelar":   cmdCongelar,
	"resultados": cmdResultados,
	"exportar":   cmdExportar,
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run ejecuta el subcomando de args y devuelve el código de salida:
// 0 bien, 1 errores de validación, 2 error de uso o de E/S.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "ayuda":
		fmt.Fprint(stdout, usage)
		return 0
	}
	cmd, ok := commands[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "zoem: comando desconocido: %q\n\n%s", args[0], usage)
		return 2
	}
	return cmd(args[1:], stdout, stderr)
}
