# Zoem

> Llevar un proyecto de la idea al código verificado, con requisitos trazables a tests.

Zoem es un plugin de Claude Code más una CLI pequeña en Go (`zoem`). Las skills del plugin guían cada fase:
1. levantamiento
2. requisitos
3. arquitectura
4. UI
5. pruebas
6. plan
7. construcción
8. revisión
9. despliegue

La CLI se encarga de lo que no debe decidir un modelo: IDs, validación, trazabilidad, pruebas congeladas y resultados reales de los tests.

Este repositorio contiene por ahora el **núcleo de la CLI** (plan 1). El Excel (`exportar`/`importar`) y las skills del plugin llegan en los planes 2 y 3. El diseño completo está en [`docs/superpowers/specs/2026-12-04-zoem-design.md`](docs/superpowers/specs/2026-12-04-zoem-design.md).

## Instalación para desarrollo

```sh
nix develop          # entorno con Go
make test            # go test -race ./...
make dist            # binarios en dist/ para linux y darwin (amd64, arm64)
bin/zoem --help      # el wrapper elige el binario de tu sistema
```

## Comandos

| Comando | Qué hace |
|---|---|
| `zoem nuevo req --tipo FUN\|NFR\|INT --titulo T` | Crea el siguiente `REQ-<TIPO>-NNN` (Borrador, versión 0.1) |
| `zoem nuevo tc --req R --titulo T` | Crea el siguiente caso del requisito: `TC-FUN-001-A`, `-B`… |
| `zoem nuevo bug --caso TC --resumen S` | Crea el siguiente `BUG-NNN` (Abierto) |
| `zoem validar [--fase pruebas\|construir\|revisar] [--req R1,R2]` | Comprueba esquema, catálogos, IDs, trazabilidad y pruebas congeladas |
| `zoem estado [--req R1,R2]` | Muestra en qué fase está cada requisito y qué falta |
| `zoem congelar [--req R1,R2]` | Fija con sha256 el requisito, sus casos y sus archivos de test |
| `zoem resultados` | Ejecuta los tests de `zoem/config.yaml` y registra el JUnit |

**Códigos de salida:** `0` todo bien · `1` errores de validación o precondiciones · `2` error de uso o de lectura/escritura.

`zoem` busca la raíz del proyecto subiendo hasta encontrar `zoem/` o `.git`, así que se puede ejecutar desde cualquier subcarpeta.

## Un recorrido real

Todas estas salidas son reales, copiadas de una ejecución.

**1. Crear un requisito.** Nace como borrador 0.1:

```
$ zoem nuevo req --tipo FUN --titulo "Inicio de sesión"
creado: zoem/requisitos/REQ-FUN-001.yaml
$ zoem estado
REQ          ESTADO    CASOS  CONGELADOS  PASS/FAIL  SIGUIENTE
REQ-FUN-001  Borrador  0      0           0/0        completar y aprobar requisito
resumen: 1 requisitos, 0 verificados
```

**2. Redactarlo y pasarlo a revisión.** Esta primera redacción tiene dos fallos típicos: no usa "deberá" y dice "rápida", que no se puede medir:

```
$ zoem validar
error: REQ-FUN-001: la declaración no contiene 'deberá'
aviso: REQ-FUN-001: término vago: rápida
aviso: REQ-FUN-001: verificación 'Prueba' sin casos
resultado: 1 errores, 2 avisos
```

**3. Corregir la redacción.** La declaración pasa a decir "…el Sistema deberá autenticar su identidad en menos de 1 segundo". Con el visto bueno del usuario, el requisito queda `estado: Aprobado`, `version: "1.0"`:

```
$ zoem validar
aviso: REQ-FUN-001: verificación 'Prueba' sin casos
resultado: 0 errores, 1 avisos
```

**4. Escribir el caso de prueba (antes del código) y congelarlo:**

```
$ zoem nuevo tc --req REQ-FUN-001 --titulo "Login correcto"
creado: zoem/pruebas/TC-FUN-001-A.yaml
$ zoem congelar
nuevo: tests/login_test.sh
nuevo: zoem/pruebas/TC-FUN-001-A.yaml
nuevo: zoem/requisitos/REQ-FUN-001.yaml
```

**5. Ejecutar los tests.** Todavía no hay implementación, así que el test está en rojo:

```
$ zoem resultados
TC-FUN-001-A: Fallido / Fail
resultado: 0 pass, 1 fail, 0 bloqueados
$ zoem estado
REQ          ESTADO    CASOS  CONGELADOS  PASS/FAIL  SIGUIENTE
REQ-FUN-001  Aprobado  1      1           0/1        construir
resumen: 1 requisitos, 0 verificados
```

**6. La trampa que Zoem detecta.** Si el agente "arregla" el test en vez del código:

```
$ zoem validar
error: TC-FUN-001-A: prueba congelada modificada: tests/login_test.sh
resultado: 1 errores, 0 avisos
```

Para cambiar de verdad una prueba congelada hay que volver a aprobarla y a congelarla. El cambio queda visible en el diff de `zoem/zoem.lock`, que además se puede comprobar con `sha256sum -c zoem/zoem.lock`.

## Archivos en tu proyecto

```
zoem/
  requisitos/REQ-FUN-001.yaml   # un archivo por requisito (ISO 29148)
  pruebas/TC-FUN-001-A.yaml     # un archivo por caso de prueba (ISO 29119-3)
  defectos/BUG-001.yaml         # un archivo por defecto
  resultados.yaml               # solo lo escribe `zoem resultados`
  zoem.lock                     # solo lo escribe `zoem congelar`
  config.yaml                   # comando de tests y catálogos propios
```

### Requisito

```yaml
id: REQ-FUN-001
tipo: Funcional                 # Funcional | No Funcional | Interfaz
titulo: Inicio de sesión
version: "1.0"                  # 0.x = preliminar; 1.0 = visto bueno del usuario
fecha: "2026-12-04"
estado: Aprobado                # Borrador | En revisión | Aprobado | Implementado | Verificado
declaracion: Cuando un usuario registrado envíe credenciales válidas, el Sistema deberá autenticar su identidad en menos de 1 segundo.
prioridad: Must Have            # Must Have | Should Have | Could Have | Won't Have
verificacion: Prueba            # Prueba | Inspección | Análisis | Demostración
criterios: |
  DADO un usuario registrado con credenciales válidas
  CUANDO envía el formulario de inicio de sesión
  ENTONCES el sistema responde 200 y crea una sesión
```

Otros campos opcionales: `fuente`, `necesidad`, `actores`, `precondiciones`, `postcondiciones`, `riesgo`, `estabilidad`, `esfuerzo`, `origen`, `depende_de`, `calidad`, `observaciones`. Qué casos cubren el requisito no se escribe a mano: se calcula a partir del campo `requisito` de cada caso.

### Caso de prueba

```yaml
id: TC-FUN-001-A
requisito: REQ-FUN-001
titulo: Login correcto
nivel: Sistema                  # Unitaria | Integración | Sistema | Aceptación
tipo: Funcional                 # Funcional | Seguridad | Rendimiento | Usabilidad | Regresión
prioridad: Alta                 # Alta | Media | Baja
esperado: HTTP 200 y cookie de sesión
automatizada: true
archivo: tests/login_test.go    # un archivo de test de aceptación por caso
```

El test automatizado tiene que llevar el ID en su nombre, en cualquier formato: `TestTC_FUN_001_A_login`, `test_tc_fun_001_a` o `"TC-FUN-001-A: login"`.

### config.yaml

```yaml
pruebas:
  comando: "gotestsum --junitfile zoem/.junit.xml ./..."   # o: pytest --junitxml=zoem/.junit.xml
  junit: zoem/.junit.xml
catalogos:                       # opcional: sustituye un catálogo completo
  riesgo: [Crítico, Alto, Medio, Bajo]
```

`zoem resultados` borra el JUnit anterior, ejecuta el comando y solo acepta un JUnit generado en esa misma ejecución. Que los tests fallen no es un error; que no haya JUnit nuevo, sí.

## Reglas de `validar`

- **Integridad** (siempre, también en el hook de commit):
  - IDs y nombres de archivo;
  - catálogos;
  - referencias entre requisitos, casos y defectos;
  - "deberá" y Dado/Cuando/Entonces a partir de "En revisión";
  - la versión: un borrador es 0.x y un requisito aprobado es ≥ 1.0;
  - el hash de las pruebas congeladas;
  - que un Pass automatizado venga de JUnit.
- **Por fase** (`--fase`):
  - `pruebas`: los requisitos están aprobados.
  - `construir`: los casos existen, están completos y congelados.
  - `revisar`: todo en Pass, ningún Fail sin defecto y ningún defecto Crítico o Alto abierto.
- **Avisos:**
  - posible requisito no singular;
  - términos vagos;
  - método de verificación incoherente;
  - casos sin resultado.
