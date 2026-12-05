# Zoem CLI — Núcleo (plan 1 de 3) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Construir la CLI `zoem` con 5 de sus 7 comandos (`nuevo`, `validar`, `estado`, `congelar`, `resultados`), probada y distribuible como binario en `dist/` con el wrapper `bin/zoem`.

**Architecture:** Un solo paquete `internal/zoem` (modelo, carga, IDs, validación, lock, JUnit y estado), dividido en archivos por responsabilidad, más `cmd/zoem`, que despacha los subcomandos con `flag` de la librería estándar a través de `run(args, stdout, stderr) int`. Los datos viven en YAML bajo `zoem/` en el proyecto del usuario. El plan 2 añade `exportar`/`importar` (Excel) y el plan 3 el plugin (skills, agentes, hooks).

**Tech Stack:** Go 1.26 (nixpkgs `go` 1.26.7, vía `flake.nix`) · `gopkg.in/yaml.v3` · todo lo demás de la librería estándar.

**Spec:** `docs/superpowers/specs/2026-12-04-zoem-design.md`

## Global Constraints

- Module path: `github.com/Davfyx07/zoem`; `go 1.26` en go.mod; `CGO_ENABLED=0`.
- Única dependencia externa en este plan: `gopkg.in/yaml.v3`. Subcomandos con el paquete `flag`; nada de cobra o similares.
- Solo dos paquetes: `internal/zoem` y `cmd/zoem`.
- Identificadores Go en inglés. Nombres de comandos, flags, claves YAML y mensajes de la CLI en español.
- Códigos de salida: `0` todo bien · `1` errores de validación o precondiciones · `2` error de uso o de lectura/escritura.
- Tope de 7 comandos en total. Este plan implementa 5 y no añade ninguno más.
- Rutas, relativas a la raíz del proyecto: `zoem/requisitos/`, `zoem/pruebas/`, `zoem/defectos/`, `zoem/resultados.yaml`, `zoem/zoem.lock`, `zoem/config.yaml`.
- Valores de catálogo literales (spec §5.1):
  - `tipo_req`: Funcional, No Funcional, Interfaz (prefijos FUN, NFR, INT)
  - `estado_req`: Borrador, En revisión, Aprobado, Implementado, Verificado
  - `prioridad_req`: Must Have, Should Have, Could Have, Won't Have
  - `riesgo`: Alto, Medio, Bajo
  - `estabilidad`: Alta, Media, Baja
  - `verificacion`: Prueba, Inspección, Análisis, Demostración
  - `nivel`: Unitaria, Integración, Sistema, Aceptación
  - `tipo_tc`: Funcional, Seguridad, Rendimiento, Usabilidad, Regresión
  - `prioridad_tc` y `prioridad_bug`: Alta, Media, Baja
  - `estado_ejecucion`: Pendiente, En Ejecución, Aprobado / Pass, Fallido / Fail, Bloqueado
  - `severidad`: Crítica, Alta, Media, Baja
  - `estado_bug`: Abierto, En Corrección, Listo para Retest, Cerrado
- Formato de los hallazgos en la salida: `error: <ID>: <mensaje>` / `aviso: <ID>: <mensaje>` y una línea final `resultado: N errores, M avisos`.
- Toda función exportada lleva comentario godoc (documentación obligatoria, spec Obj. 8).
- Commits sin `Co-Authored-By` ni atribución a IA.
- Todos los comandos se ejecutan dentro del devShell: `nix develop -c <comando>`.

## Review Focus

1. **Ejecutar `zoem` desde un subdirectorio del proyecto:** tiene que encontrar la raíz (subiendo hasta `zoem/` o `.git`) y no crear un `zoem/` nuevo en el subdirectorio. → Task 2.
2. **"deberá" sin tilde o en mayúscula** ("Deberá", "debera"): tiene que aceptarse. → Task 4.
3. **Más de 26 casos de prueba en un requisito:** los IDs siguen con AA, AB… sin chocar. → Task 3.
4. **JUnit con `<testsuites>` anidados, IDs en minúscula y testcases que no corresponden a ningún caso:** se registran bien y los desconocidos se avisan, sin romper. → Task 7.
5. **Una clave YAML mal escrita** (`declaración` con tilde, `prioridad: must have` en minúscula): error claro que nombra el archivo y el campo, nunca ignorarla en silencio. → Tasks 2 y 4.

## File Structure

```
flake.nix, flake.lock, go.mod, go.sum, .gitignore, Makefile, README.md
bin/zoem                          # wrapper sh → dist/zoem-<os>-<arch>
cmd/zoem/main.go                  # run() + despacho de subcomandos y uso
cmd/zoem/{nuevo,validar,congelar,resultados,estado}.go   # un archivo por subcomando
cmd/zoem/*_test.go, cmd/zoem/testdata/plantillas/        # tests de extremo a extremo
internal/zoem/model.go            # tipos Requirement, TestCase, Defect, Result, Config, Finding
internal/zoem/catalog.go          # catálogos de serie + TypePrefix
internal/zoem/load.go             # FindRoot, Load
internal/zoem/ids.go              # NewRequirement, NewTestCase, NewDefect
internal/zoem/validate.go         # Validate, Options, HasErrors
internal/zoem/lock.go             # Freeze, lectura/escritura del lock, checkLock
internal/zoem/junit.go            # ParseJUnit, CaseID
internal/zoem/results.go          # RunTests, RecordResults, SaveResults
internal/zoem/status.go           # StatusRows
internal/zoem/*_test.go
```

---

### Task 1: Esqueleto del proyecto y `run`

**Files:**
- Create: `flake.nix`, `go.mod`, `.gitignore`, `cmd/zoem/main.go`
- Test: `cmd/zoem/main_test.go`

**Interfaces:**
- Produces: `func run(args []string, stdout, stderr io.Writer) int` en `cmd/zoem/main.go`; `main()` llama a `os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))`.

- [ ] **Step 1: Crear `flake.nix`** con `inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable"` y `devShells.<system>.default = mkShell { packages = [ go ]; }` para `x86_64-linux`, `aarch64-linux`, `x86_64-darwin` y `aarch64-darwin`. `.gitignore`: `dist/` y `zoem/.junit.xml`.
- [ ] **Step 2: Inicializar el módulo**

Run: `nix develop -c go mod init github.com/Davfyx07/zoem && nix develop -c go mod edit -go=1.26 && nix develop -c go version`
Expected: `go version go1.26.7 …`. Se genera `flake.lock`.

- [ ] **Step 3: Escribir los tests que fallan**

```go
func TestRunNoArgsPrintsUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 { t.Fatalf("code=%d", code) }
	if !strings.Contains(errb.String(), "uso: zoem <comando>") { t.Fatal(errb.String()) }
}
func TestRunUnknownCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"volar"}, &out, &errb); code != 2 { t.Fatalf("code=%d", code) }
	if !strings.Contains(errb.String(), `comando desconocido: "volar"`) { t.Fatal(errb.String()) }
}
```

- [ ] **Step 4: Ejecutar y ver que fallan**

Run: `nix develop -c go test ./cmd/zoem/`
Expected: FAIL (`undefined: run`).

- [ ] **Step 5: Implementar `run`.** Recibe un `switch` con los 5 subcomandos; cada uno es un stub que se rellena en su task. El texto de uso lista los 5 comandos con una línea cada uno.
- [ ] **Step 6: Ejecutar** `nix develop -c go test ./... && nix develop -c go vet ./...` → PASS.
- [ ] **Step 7: Commit**

```bash
git add flake.nix flake.lock go.mod .gitignore cmd/
git commit -m "feat: esqueleto de la CLI zoem"
```

---

### Task 2: Modelo, catálogos y carga del proyecto

**Files:**
- Create: `internal/zoem/model.go`, `internal/zoem/catalog.go`, `internal/zoem/load.go`
- Test: `internal/zoem/load_test.go`, `internal/zoem/helpers_test.go`

**Interfaces:**
- Produces (`package zoem`):
  - Constantes `Dir = "zoem"`, `ReqDir = "zoem/requisitos"`, `TestDir = "zoem/pruebas"`, `DefectDir = "zoem/defectos"`, `ResultsFile = "zoem/resultados.yaml"`, `LockFile = "zoem/zoem.lock"`, `ConfigFile = "zoem/config.yaml"`.
  - Tipos de modelo:
    - `type Requirement struct` con `File string \`yaml:"-"\`` y los campos, en este orden y con estas etiquetas YAML: `ID id`, `Type tipo`, `Title titulo`, `Version version`, `Date fecha` (string), `Status estado`, `Source fuente`, `Need necesidad`, `Statement declaracion`, `Actors actores` ([]string), `Preconditions precondiciones`, `Postconditions postcondiciones`, `Priority prioridad`, `Risk riesgo`, `Stability estabilidad`, `Effort esfuerzo` (float64), `Origin origen` ([]string), `DependsOn depende_de` ([]string), `Verification verificacion`, `Criteria criterios`, `Quality calidad` ([]string), `Notes observaciones`.
    - `type TestCase struct` con `File` y los campos `ID id`, `Requirement requisito`, `Module modulo`, `Title titulo`, `Objective objetivo`, `Level nivel`, `Type tipo`, `Priority prioridad`, `Preconditions precondiciones`, `Data datos`, `Steps pasos` ([]string), `Expected esperado`, `Automated automatizada` (bool), `TestFile archivo`.
    - `type Defect struct` con `File` y los campos `ID id`, `Case caso`, `Summary resumen`, `Steps pasos` (string), `Severity severidad`, `Priority prioridad`, `Status estado`, `Owner responsable`.
    - `type Result struct` con `Status estado`, `Actual obtenido`, `Owner responsable`, `Date fecha`, `Source fuente`, `Evidence evidencias`.
  - Configuración: `type Config struct { Tests TestsConfig \`yaml:"pruebas"\`; Catalogs map[string][]string \`yaml:"catalogos"\` }`; `type TestsConfig struct { Command string \`yaml:"comando"\`; JUnit string \`yaml:"junit"\` }`.
  - Hallazgos: `type Severity int` con `const (Error Severity = iota; Warning)`; `type Finding struct { Severity Severity; ID string; Msg string }`.
  - `type Project struct { Root string; Reqs []Requirement; Tests []TestCase; Defects []Defect; Results map[string]Result; Config Config; Catalogs map[string][]string; LoadErrors []Finding }`.
  - `func DefaultCatalogs() map[string][]string`, con las claves y valores de Global Constraints.
  - `var TypePrefix = map[string]string{"Funcional": "FUN", "No Funcional": "NFR", "Interfaz": "INT"}`.
  - `func FindRoot(start string) string`: sube desde `start` hasta encontrar un directorio `zoem/`; si no lo encuentra, hasta un `.git`; si tampoco, devuelve `start`.
  - `func Load(root string) (*Project, error)`: devuelve error solo en fallos de E/S distintos de "no existe". Los YAML ilegibles o con campos desconocidos van a `LoadErrors` y la carga sigue con el resto.

- [ ] **Step 1: Escribir los helpers de test** en `helpers_test.go`:
  - `writeFile(t, root, rel, body string)`, que crea los directorios intermedios.
  - `validReq(id, status string) string`: un YAML completo y válido; `tipo` sale del prefijo del ID; `declaracion` contiene "deberá"; `criterios` tiene DADO/CUANDO/ENTONCES; `prioridad: Must Have`; `verificacion: Prueba`; `version` = `"0.1"` si el estado es Borrador y `"1.0"` en cualquier otro.
  - `validTC(id, req string, automated bool, file string) string`: YAML completo con `nivel: Sistema`, `tipo: Funcional`, `prioridad: Alta`, `esperado: ok`.
- [ ] **Step 2: Escribir los tests que fallan**

```go
func TestLoadReadsAllKinds(t *testing.T) // 1 REQ, 1 TC, 1 BUG, resultados.yaml con TC-FUN-001-A y config.yaml → len 1/1/1, Results["TC-FUN-001-A"].Status == "Aprobado / Pass", Config.Tests.Command no vacío, Reqs[0].File == "zoem/requisitos/REQ-FUN-001.yaml"
func TestLoadUnknownFieldIsLoadError(t *testing.T) // REQ con clave "declaración:" → len(LoadErrors)==1, Severity==Error, Msg contiene "zoem/requisitos/REQ-FUN-001.yaml" y "declaración"; Reqs vacío
func TestLoadMissingDirIsEmptyProject(t *testing.T) // root sin zoem/ → err nil, todo vacío, Catalogs == DefaultCatalogs()
func TestConfigOverridesCatalog(t *testing.T) // catalogos: {riesgo: [Crítico, Alto]} → p.Catalogs["riesgo"] == [Crítico Alto]; el resto igual que los de serie
func TestConfigUnknownCatalogIsLoadError(t *testing.T) // catalogos: {colores: [x]} → LoadErrors contiene "catálogo desconocido: colores"
func TestFindRootWalksUpToZoemDir(t *testing.T) // root/zoem/ existe; FindRoot(root/a/b) == root
func TestFindRootFallsBackToGit(t *testing.T) // root/.git existe y no hay zoem/; FindRoot(root/x) == root
func TestFindRootDefaultsToStart(t *testing.T) // sin marcadores → start
```

- [ ] **Step 3: Ejecutar** `nix develop -c go test ./internal/zoem/` → FAIL (símbolos no definidos).
- [ ] **Step 4: Implementar.** Se añade la dependencia con `go get gopkg.in/yaml.v3`. Cada YAML se decodifica con `yaml.NewDecoder` y `KnownFields(true)`. Formato del error: `<ruta>: no se puede leer: <error de yaml>`; el ID del hallazgo es el nombre del archivo sin extensión. `Catalogs` = los de serie con las sustituciones de config aplicadas por clave.
- [ ] **Step 5: Ejecutar** `nix develop -c go test ./internal/zoem/` → PASS.
- [ ] **Step 6: Commit** `git add go.mod go.sum internal/ && git commit -m "feat: modelo y carga del proyecto zoem"`

---

### Task 3: `zoem nuevo`

**Files:**
- Create: `internal/zoem/ids.go`, `cmd/zoem/nuevo.go`, `cmd/zoem/helpers_test.go`
- Test: `internal/zoem/ids_test.go`, `cmd/zoem/nuevo_test.go`

**Interfaces:**
- Consumes: el modelo, `TypePrefix` y las constantes de ruta de la Task 2.
- Produces:
  - `func NewRequirement(root, prefix, title string, now time.Time) (rel string, err error)`
  - `func NewTestCase(root, reqID, title string) (rel string, err error)`: error si el REQ no existe.
  - `func NewDefect(root, tcID, summary string) (rel string, err error)`: error si el TC no existe.
  - `func suffix(n int) string`: 0→"A", 25→"Z", 26→"AA", 27→"AB".
  - En cmd: `mkProject(t, files map[string]string) string`, que crea un directorio temporal con esos archivos y hace `t.Chdir` a él.

Reglas de asignación de IDs:
- El número nuevo es el **máximo existente + 1**; los huecos no se reutilizan.
- NNN se rellena a 3 dígitos.
- La letra de un TC es `suffix(cantidad de TCs del REQ)`.
- El archivo se crea con `os.OpenFile(…, O_CREATE|O_EXCL)`. Si ya existe, se prueba con el siguiente número o letra, hasta 1000 intentos.

Contenido inicial de cada archivo (todas las claves presentes, sin `omitempty`):
- **REQ:** `estado: Borrador`, `version: "0.1"` (preliminar), `fecha` = `now` en formato `2006-01-02` y `tipo` = el nombre largo del prefijo.
- **TC:** `requisito` y `titulo` rellenos, `automatizada: false`.
- **BUG:** `caso` y `resumen` rellenos, `estado: Abierto`.

- [ ] **Step 1: Escribir los tests que fallan**

```go
func TestNewRequirementNumbering(t *testing.T) // existen REQ-FUN-001 y REQ-FUN-003 → crea REQ-FUN-004; con prefijo NFR en proyecto vacío → REQ-NFR-001
func TestNewRequirementSkeletonLoads(t *testing.T) // Load tras crear → Status "Borrador", Version "0.1", Date "2026-12-04" (now fijo), Type "Funcional", 0 LoadErrors
func TestNewTestCaseLetters(t *testing.T) // REQ-FUN-001 sin TCs → TC-FUN-001-A, luego TC-FUN-001-B
func TestSuffix(t *testing.T) // 0:"A" 25:"Z" 26:"AA" 27:"AB" 701:"ZZ"
func TestNewTestCaseMissingReq(t *testing.T) // REQ-FUN-009 inexistente → err contiene "no existe: REQ-FUN-009"
func TestNewDefectNumbering(t *testing.T) // primero BUG-001; Status "Abierto"
func TestNewRequirementConcurrent(t *testing.T) // 20 goroutines → 20 archivos distintos REQ-FUN-001..020
```
En `cmd/zoem/nuevo_test.go`:
```go
func TestNuevoReq(t *testing.T) // run(["nuevo","req","--tipo","FUN","--titulo","Login"]) → 0, stdout "creado: zoem/requisitos/REQ-FUN-001.yaml"
func TestNuevoBadTipo(t *testing.T) // --tipo XYZ → 2, stderr contiene "--tipo debe ser FUN, NFR o INT"
func TestNuevoTcNeedsReq(t *testing.T) // nuevo tc sin --req → 2
```

- [ ] **Step 2: Ejecutar** `nix develop -c go test ./...` → FAIL.
- [ ] **Step 3: Implementar** `ids.go` y `cmd/zoem/nuevo.go`. Formas: `nuevo req --tipo FUN|NFR|INT --titulo T`, `nuevo tc --req R --titulo T`, `nuevo bug --caso TC --resumen S`. Todas las flags son obligatorias; si falta alguna, exit 2 con su nombre. La raíz es `FindRoot(cwd)`.
- [ ] **Step 4: Ejecutar** `nix develop -c go test -race ./...` → PASS.
- [ ] **Step 5: Commit** `git commit -am "feat: zoem nuevo (IDs sin colisiones)"`. Añadir antes los archivos nuevos con `git add`.

---

### Task 4: `zoem validar`: integridad y avisos

**Files:**
- Create: `internal/zoem/validate.go`, `cmd/zoem/validar.go`
- Test: `internal/zoem/validate_test.go`, `cmd/zoem/validar_test.go`

**Interfaces:**
- Consumes: `Project` y `Load` (Task 2).
- Produces:
  - `type Options struct { Phase string; Scope []string }`. `Scope` son IDs de REQ; vacío = todo. Un TC está en el alcance si su `requisito` lo está.
  - `func Validate(p *Project, opt Options) []Finding`: devuelve primero `p.LoadErrors` y después los hallazgos ordenados por ID.
  - `func HasErrors(fs []Finding) bool`
  - `func inScope(reqID string, scope []string) bool`
  - Un gancho `checkLock(p) []Finding` que de momento devuelve nil; lo implementa la Task 5.

Reglas de integridad. Todas son `Error`; los textos son mensajes de la CLI:
1. **REQ, siempre:**
   - `id`, `tipo`, `titulo` y `estado` no vacíos.
   - El ID cumple `^REQ-(FUN|NFR|INT)-\d{3}$`, el prefijo corresponde a `tipo` vía `TypePrefix` y coincide con el nombre del archivo.
   - Sin IDs duplicados.
   - **Versión:** `version` cumple `^\d+\.\d+$`. Borrador exige una versión mayor `0` ("borrador con versión oficial: use 0.x"). Aprobado, Implementado y Verificado exigen una versión mayor ≥ `1` ("aprobado sin versión oficial: debe ser 1.0 o superior"). En revisión admite cualquiera.
2. **REQ con `estado` distinto de Borrador**, además:
   - `prioridad` y `verificacion` no vacíos.
   - `declaracion` contiene "deberá", comparando en minúsculas y sin tildes (se acepta "Deberá" y "debera"); si no, "la declaración no contiene 'deberá'".
   - `criterios` contiene las palabras DADO, CUANDO y ENTONCES (sin distinguir mayúsculas); si no, "criterios sin Dado/Cuando/Entonces".
3. **TC, siempre:**
   - `id`, `requisito` y `titulo` no vacíos.
   - El ID cumple `^TC-(FUN|NFR|INT)-\d{3}-[A-Z]{1,2}$`, su parte `FUN-001` coincide con el `requisito` y coincide con el nombre del archivo.
   - El `requisito` existe; si no, "apunta a un requisito inexistente: REQ-X".
   - Si `automatizada`: `archivo` no vacío y el archivo existe bajo la raíz.
4. **BUG, siempre:** `id`, `caso`, `resumen` y `estado` no vacíos; el ID cumple `^BUG-\d{3}$`; el `caso` existe.
5. **Catálogos:** todo campo de enumeración no vacío tiene que estar en su catálogo. Si no, "valor fuera de catálogo en <clave>: <valor> (permitidos: …)".
6. **Resultados:**
   - Un REQ `Verificado` con algún TC suyo cuyo resultado no sea `Aprobado / Pass` → "declarado Verificado pero TC-X no está en Pass".
   - Un TC automatizado con resultado `Aprobado / Pass` y `fuente` sin el prefijo `junit:` → "Pass sin fuente junit".

Avisos (`Warning`):
- La declaración contiene "deberá" más de una vez → "posible requisito no singular".
- `verificacion` ≠ `Prueba` y hay algún TC automatizado → "verificación '<v>' pero tiene casos automatizados".
- `verificacion` = `Prueba`, el REQ no está en Borrador y no tiene TCs → "verificación 'Prueba' sin casos".
- La declaración contiene alguno de estos términos (sin distinguir mayúsculas): rápido, rápida, amigable, robusto, robusta, eficiente, fácil, intuitivo, intuitiva, y/o, etc., entre otros → "término vago: <x>".
- Un TC automatizado sin resultado → "sin resultado".
- `resultados.yaml` contiene un ID de TC que no existe → "resultado de un caso inexistente".

En cmd, `validar [--fase F] [--req R1,R2]`:
- Imprime los hallazgos con el formato de Global Constraints.
- Exit 1 si `HasErrors`.
- Un `--req` con un ID que no existe → exit 2.
- En esta task `--fase` solo se parsea; la Task 6 le da comportamiento.

- [ ] **Step 1: Escribir los tests que fallan.** Un test de tabla, `TestValidateRules`, con un caso por cada regla y cada aviso. Cada caso monta un proyecto con `writeFile` y las funciones `validReq`/`validTC`, cambiando un solo campo, y comprueba que aparece un `Finding` con la severidad esperada, el ID esperado y un fragmento del mensaje. Además:

```go
func TestValidateCleanProject(t *testing.T) // validReq("REQ-FUN-001","Aprobado") + validTC(...,false,"") → 0 findings
func TestValidateDeberaVariants(t *testing.T) // "Deberá", "debera", "DEBERÁ" → sin error de 'deberá'
func TestValidateBorradorSkipsContentRules(t *testing.T) // Borrador con declaracion "" → sin errores
func TestValidateLoadErrorsFirst(t *testing.T) // YAML roto + otro REQ con error → findings[0] es el de carga
```
En cmd: `TestValidarExitCodes`. Proyecto limpio → 0 y la línea `resultado: 0 errores, 0 avisos`. Caso con un requisito inexistente → 1 y `error: TC-FUN-002-A: apunta a un requisito inexistente: REQ-FUN-002`. `--req REQ-NOPE-1` → 2.

- [ ] **Step 2: Ejecutar** `nix develop -c go test ./...` → FAIL.
- [ ] **Step 3: Implementar.** La normalización de tildes puede ser un `strings.NewReplacer` de á,é,í,ó,ú→a,e,i,o,u; no hace falta `x/text`.
- [ ] **Step 4: Ejecutar** `nix develop -c go test ./...` → PASS.
- [ ] **Step 5: Commit** `git add internal cmd && git commit -m "feat: zoem validar (integridad y avisos)"`

---

### Task 5: `zoem congelar` y comprobación del lock

**Files:**
- Create: `internal/zoem/lock.go`, `cmd/zoem/congelar.go`
- Modify: `internal/zoem/validate.go` (rellenar `checkLock`)
- Test: `internal/zoem/lock_test.go`, `cmd/zoem/congelar_test.go`

**Interfaces:**
- Consumes: `Project`, `Options`, `inScope`, `Finding` (Tasks 2 y 4).
- Produces:
  - `func Freeze(p *Project, scope []string) (changes []string, problems []Finding, err error)`
  - `func readLock(root string) (map[string]string, error)`: ruta → sha256 en hexadecimal.
  - `checkLock(p *Project) []Finding`

Formato del lock: compatible con `sha256sum -c`. Una línea por archivo, `<hex>  <ruta relativa>\n`, ordenadas por ruta.

Qué entra en el lock: por cada REQ del alcance, su archivo YAML, los YAML de sus TCs y el `archivo` de cada TC automatizado (sin duplicados). Las entradas que quedan fuera del alcance se conservan tal cual.

Precondiciones de `Freeze`. Si falla alguna, `problems` no está vacío y el lock no se escribe:
- REQ en estado Aprobado, Implementado o Verificado.
- Al menos un TC.
- Cada TC tiene `nivel`, `tipo`, `prioridad` y `esperado` no vacíos.
- El `archivo` de cada TC automatizado existe.

`changes`: líneas `nuevo: <ruta>`, `cambiado: <ruta>` y `quitado: <ruta>` (esta última para entradas del alcance cuyo archivo ya no entra).

`checkLock`: para cada entrada se recalcula el hash.
- Archivo inexistente → Error "archivo congelado no encontrado: <ruta>".
- Hash distinto bajo `zoem/requisitos/` → Error con el ID del REQ, "requisito modificado tras congelar: volver a aprobar y congelar".
- Hash distinto en cualquier otro sitio → Error con el ID del TC correspondiente, "prueba congelada modificada: <ruta>".

- [ ] **Step 1: Escribir los tests que fallan**

```go
func TestFreezeWritesSortedLock(t *testing.T) // REQ Aprobado + TC automatizado con tests/a_test.go → lock con 3 líneas ordenadas, cada una "<64 hex>  <ruta>"; changes contiene "nuevo: zoem/requisitos/REQ-FUN-001.yaml"
func TestFreezeRefusesDraft(t *testing.T) // REQ Borrador → problems[0].Msg contiene "Borrador"; lock no existe
func TestFreezeRefusesNoCases(t *testing.T) // REQ Aprobado sin TC → problems con "sin casos de prueba"
func TestValidateDetectsModifiedTest(t *testing.T) // congelar, añadir una línea a tests/a_test.go → Error "prueba congelada modificada: tests/a_test.go"
func TestValidateDetectsModifiedReq(t *testing.T) // congelar, cambiar titulo del REQ → Error "requisito modificado tras congelar"
func TestRefreezeReportsChanged(t *testing.T) // congelar, cambiar test, congelar otra vez → changes contiene "cambiado: tests/a_test.go"
func TestFreezeScopeKeepsOthers(t *testing.T) // congelar REQ-FUN-001 y después REQ-FUN-002 con --req → el lock conserva las entradas de ambos
```
En cmd: `TestCongelarCmd`. Si sale bien → 0 e imprime los changes. Si falla una precondición → 1 e imprime `error: …`.

- [ ] **Step 2: Ejecutar** `nix develop -c go test ./...` → FAIL.
- [ ] **Step 3: Implementar** `lock.go` y `congelar [--req R1,R2]`. La escritura es atómica: archivo temporal + `os.Rename`.
- [ ] **Step 4: Ejecutar** `nix develop -c go test ./...` → PASS. Comprobar a mano que `sha256sum -c zoem/zoem.lock` da OK en el proyecto de prueba.
- [ ] **Step 5: Commit** `git add internal cmd && git commit -m "feat: zoem congelar y detección de pruebas modificadas"`

---

### Task 6: `validar --fase` y alcance por funcionalidad

**Files:**
- Modify: `internal/zoem/validate.go`, `cmd/zoem/validar.go`
- Test: `internal/zoem/phase_test.go`, más casos en `cmd/zoem/validar_test.go`

**Interfaces:**
- Consumes: `Options.Phase` y `Options.Scope`, `readLock` (Task 5).
- Produces: `const (PhaseTests = "pruebas"; PhaseBuild = "construir"; PhaseReview = "revisar")`. Cualquier otro valor no vacío de `--fase` → exit 2 con el texto "fase desconocida".

Reglas de fase (Error, solo para REQs dentro del alcance):
- **pruebas:** el REQ no está en Borrador ni En revisión → "fase pruebas: REQ-X no está aprobado".
- **construir:** el REQ tiene ≥1 TC → "sin casos de prueba". Cada TC tiene `nivel`, `tipo`, `prioridad` y `esperado` → "caso incompleto". Cada TC y su archivo están en el lock → "TC-X no está congelado".
- **revisar:** cada TC automatizado tiene resultado `Aprobado / Pass` → "TC-X no está en Pass". Ningún TC del alcance en `Fallido / Fail` sin un BUG cuyo `caso` sea ese TC → "TC-X en Fail sin defecto". Ningún BUG de un TC del alcance con severidad Crítica o Alta y estado distinto de Cerrado → "defecto abierto BUG-N (Crítica)".

La integridad (Task 4) se comprueba **siempre** y sobre todo el proyecto. El alcance solo limita las reglas de fase.

- [ ] **Step 1: Escribir los tests que fallan**: un test de tabla `TestPhaseRules` con un caso por regla, más:

```go
func TestPhaseScopeIgnoresOtherFeatures(t *testing.T) // REQ-FUN-001 Aprobado y congelado + REQ-FUN-002 Borrador; Options{Phase:"construir", Scope:["REQ-FUN-001"]} → 0 errores
func TestPhaseWithoutScopeCoversAll(t *testing.T) // mismo proyecto, Scope vacío → error de REQ-FUN-002
```
En cmd: `validar --fase volar` → 2. `validar --fase pruebas --req REQ-FUN-001,REQ-FUN-002` → parsea la lista separada por comas.

- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Implementar.** **Step 4: Ejecutar** `nix develop -c go test ./...` → PASS.
- [ ] **Step 5: Commit** `git commit -am "feat: validar por fase y alcance"`

---

### Task 7: `zoem resultados`

**Files:**
- Create: `internal/zoem/junit.go`, `internal/zoem/results.go`, `cmd/zoem/resultados.go`
- Test: `internal/zoem/junit_test.go`, `internal/zoem/results_test.go`, `cmd/zoem/resultados_test.go`

**Interfaces:**
- Consumes: `Project`, `Result`, `Config` (Task 2).
- Produces:
  - `type Case struct { Name, Classname, Status, Message string }`, con `Status` ∈ {"pass","fail","skip"}.
  - `func ParseJUnit(r io.Reader) ([]Case, error)`: acepta como raíz `<testsuites>` o `<testsuite>`, con suites anidadas a cualquier profundidad. `<failure>` o `<error>` → fail, `<skipped>` → skip, nada → pass. `Message` es el atributo `message` o, si no hay, el texto, cortado a 500 caracteres.
  - `func CaseID(s string) (string, bool)`: usa la regex sin distinción de mayúsculas `tc[-_]?(fun|nfr|int)[-_]?(\d{3})[-_]([a-z]{1,2})(?:[^a-z]|$)` y normaliza a `TC-FUN-001-A`. Se prueba primero con `Name` y luego con `Classname`.
  - `type Summary struct { Pass, Fail, Blocked int; Missing, Unknown []string }`
  - `func RecordResults(p *Project, cases []Case, source string, now time.Time) Summary`: agrupa por TC. Si hay algún fail → `Fallido / Fail` con `obtenido` = el primer mensaje; si todos son skip → `Bloqueado`; si no → `Aprobado / Pass` con `obtenido: "ok (N tests)"`. Escribe `responsable: "zoem resultados"`, `fecha` = `now` en RFC3339 y `fuente` = source. **Solo toca TCs automatizados**; los manuales se conservan. `Missing` = TCs automatizados sin ningún testcase; `Unknown` = IDs encontrados que no existen como TC.
  - `func SaveResults(root string, res map[string]Result) error`: escritura atómica con las claves ordenadas.
  - `func RunTests(root string, cfg TestsConfig, out io.Writer) (junitPath string, err error)`:
    - Si `comando` o `junit` están vacíos → error "falta pruebas.comando/pruebas.junit en zoem/config.yaml".
    - Borra el JUnit anterior y guarda la hora de inicio.
    - Ejecuta `sh -c <comando>` en `root`, con stdout y stderr hacia `out`. Que el comando salga con código distinto de 0 **no** es un error (significa que hay tests en rojo).
    - Si el JUnit no existe o su mtime es anterior al inicio (truncado al segundo) → error "el comando no generó <ruta>".

En cmd, `resultados`:
- Ejecuta `RunTests` → `ParseJUnit` → `RecordResults` con source `junit:<ruta>` → `SaveResults`.
- Imprime una línea `TC-X: <estado>` por cada TC registrado, un `aviso: …` por cada Missing o Unknown y `resultado: P pass, F fail, B bloqueados`.
- Exit 0 si se registraron resultados (aunque haya fallos). Exit 2 si hubo error de configuración, de ejecución o de JUnit.

- [ ] **Step 1: Escribir los tests que fallan**

```go
func TestCaseID(t *testing.T) // "TestTC_FUN_001_A_login"→"TC-FUN-001-A"; "test_tc_fun_001_a"→"TC-FUN-001-A"; "TC-NFR-002-B: tls"→"TC-NFR-002-B"; "TestTC_INT_010_AB"→"TC-INT-010-AB"; "TestTCFUN001Alogin"→no; "TestLogin"→no
func TestParseJUnitNested(t *testing.T) // <testsuites><testsuite><testsuite> con 1 pass, 1 failure(message="boom"), 1 skipped → 3 Cases con Status pass/fail/skip y Message "boom"
func TestParseJUnitSingleSuiteRoot(t *testing.T) // raíz <testsuite> (estilo pytest) → se lee bien
func TestRecordAggregates(t *testing.T) // TC-FUN-001-A con 2 cases (pass, fail) → "Fallido / Fail"; TC-FUN-001-B solo skip → "Bloqueado"; Summary{Pass:0,Fail:1,Blocked:1}
func TestRecordKeepsManualAndReportsMissingUnknown(t *testing.T) // TC manual con resultado previo "excel" intacto; TC automatizado sin case → Missing; case "TestTC_FUN_099_A" → Unknown
func TestRunTestsRequiresFreshJUnit(t *testing.T) // junit viejo presente + comando "true" → err "el comando no generó"; el archivo viejo fue borrado
func TestRunTestsWritesJUnit(t *testing.T) // comando que escribe un <testsuite> en zoem/.junit.xml → ruta devuelta, err nil
func TestRunTestsMissingConfig(t *testing.T) // TestsConfig{} → err contiene "falta pruebas.comando"
```
En cmd: `TestResultadosEndToEnd`. El config apunta a un comando `printf` que genera un JUnit con un pass para TC-FUN-001-A. Tras ejecutar, `resultados.yaml` tiene `estado: Aprobado / Pass` y `fuente: junit:zoem/.junit.xml`, y `validar` sale con 0.

- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Implementar.** **Step 4: Ejecutar** `nix develop -c go test ./...` → PASS.
- [ ] **Step 5: Commit** `git add internal cmd && git commit -m "feat: zoem resultados ejecuta los tests y registra JUnit"`

---

### Task 8: `zoem estado`

**Files:**
- Create: `internal/zoem/status.go`, `cmd/zoem/estado.go`
- Test: `internal/zoem/status_test.go`, `cmd/zoem/estado_test.go`

**Interfaces:**
- Consumes: `Project`, `readLock`, `inScope`.
- Produces: `type StatusRow struct { ReqID, Declared string; Cases, Frozen, Pass, Fail int; Next string; Contradiction string }` y `func StatusRows(p *Project, scope []string) []StatusRow`, ordenado por ID.

`Next`, se aplica la primera condición que se cumpla (textos exactos):
1. Borrador o En revisión → "completar y aprobar requisito".
2. 0 casos → "escribir pruebas".
3. Frozen < Cases → "congelar pruebas".
4. Pass < casos automatizados → "construir".
5. Declared ≠ Verificado → "revisar".
6. Si no → "—".

`Contradiction`: Declared = Verificado y Pass < Cases → "declarado Verificado con casos sin Pass".

En cmd, `estado [--req …]`:
- Imprime una tabla alineada con `text/tabwriter` y las columnas `REQ  ESTADO  CASOS  CONGELADOS  PASS/FAIL  SIGUIENTE`.
- Las contradicciones van en una línea `aviso: REQ-X: …`.
- Al final, `resumen: N requisitos, M verificados`.
- Siempre exit 0, salvo error de uso.

- [ ] **Step 1: Escribir los tests que fallan.** `TestStatusNext` es un test de tabla con un proyecto por cada una de las 6 ramas de `Next`, comprobando el texto exacto. `TestStatusContradiction`. En cmd, `TestEstadoPrintsTable`: stdout contiene la cabecera y `resumen: 1 requisitos, 0 verificados`.
- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Implementar.** **Step 4: Ejecutar** `nix develop -c go test ./...` → PASS.
- [ ] **Step 5: Commit** `git add internal cmd && git commit -m "feat: zoem estado"`

---

### Task 9: Prueba de aceptación con los ejemplos de las plantillas

**Files:**
- Create: `cmd/zoem/testdata/plantillas/zoem/...` (fixtures YAML), `cmd/zoem/testdata/plantillas/tests/…` (archivos de test vacíos)
- Test: `cmd/zoem/acceptance_test.go`

Fixtures (spec §9). Se pasan a mano los tres ejemplos de `~/Descargas/Plantilla_Requisitos_ISO_29148.xlsx` con sus textos y los IDs nuevos:
- **REQ-FUN-001:** Aprobado, verificación Prueba.
- **REQ-NFR-001:** Aprobado, verificación **Análisis**.
- **REQ-INT-001:** Borrador, verificación Demostración.
- **Casos:**
  - TC-FUN-001-A: automatizado, `archivo: tests/login_test.go`.
  - TC-NFR-001-A: automatizado, `archivo: tests/tls_test.go`.
  - **Fallo sembrado:** TC-FUN-002-A con `requisito: REQ-FUN-002`, que no existe.
- **resultados.yaml:**
  - TC-FUN-001-A: Pass con `fuente: junit:x`.
  - TC-NFR-001-A: `Fallido / Fail`, sin ningún BUG.

El test copia el fixture a `t.TempDir()` antes de ejecutar.

- [ ] **Step 1: Escribir el test que falla**

```go
func TestAcceptanceTemplateExamples(t *testing.T) {
	// run(["validar"]) → exit 1; stdout contiene:
	//   "error: TC-FUN-002-A: apunta a un requisito inexistente: REQ-FUN-002"
	//   "aviso: REQ-NFR-001: verificación 'Análisis' pero tiene casos automatizados"
	// Quitar TC-FUN-002-A del tempdir, luego run(["validar","--fase","revisar","--req","REQ-NFR-001"]) → exit 1; stdout contiene
	//   "error: TC-NFR-001-A: TC-NFR-001-A en Fail sin defecto"
	// run(["nuevo","bug","--caso","TC-NFR-001-A","--resumen","TLS 1.2 aceptado"]) y poner severidad Media → el error de "sin defecto" desaparece
}
```

- [ ] **Step 2: Ejecutar.** Si el test pasa a la primera, las tasks anteriores ya lo cumplen. Si falla, corregir la causa en el paquete, no en el test.
- [ ] **Step 3: Ejecutar la batería completa** `nix develop -c go test -race ./... && nix develop -c go vet ./... && test -z "$(nix develop -c gofmt -l .)"` → todo PASS y sin salida de gofmt.
- [ ] **Step 4: Commit** `git add cmd && git commit -m "test: aceptación con los ejemplos de las plantillas ISO"`

---

### Task 10: Binarios, wrapper `bin/zoem` y README

**Files:**
- Create: `Makefile`, `bin/zoem`, `README.md`

**Interfaces:**
- Produces: `make dist` → `dist/zoem-linux-amd64`, `dist/zoem-linux-arm64`, `dist/zoem-darwin-amd64` y `dist/zoem-darwin-arm64` (`CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`). `make test` → `go test -race ./...`.
- `bin/zoem` (sh, ejecutable):
  - Detecta el sistema con `uname -s` (pasado a minúsculas) y la arquitectura con `uname -m` (`x86_64`→amd64; `aarch64` o `arm64`→arm64).
  - Ejecuta `exec "$(dirname "$0")/../dist/zoem-$os-$arch" "$@"`.
  - Si el binario no existe, escribe en stderr `zoem: falta dist/zoem-$os-$arch; ejecuta 'make dist' en el plugin` y sale con 2.

- [ ] **Step 1: Escribir** `Makefile` y `bin/zoem` (`chmod +x`).
- [ ] **Step 2: Verificar en un proyecto temporal**

Run: `nix develop -c make dist && d=$(mktemp -d) && cd "$d" && git init -q && /home/davfy/Documentos/Proyectos/Zoem/bin/zoem nuevo req --tipo FUN --titulo Login && /home/davfy/Documentos/Proyectos/Zoem/bin/zoem estado`
Expected: `creado: zoem/requisitos/REQ-FUN-001.yaml` y una tabla con REQ-FUN-001, Borrador, "completar y aprobar requisito".

- [ ] **Step 3: Escribir `README.md`** en español:
  - Qué es Zoem (la línea de foco de la spec).
  - Instalación de desarrollo (`nix develop`, `make dist`).
  - **Un recorrido con ejemplos reales de salida:** `nuevo req` → editar YAML → `validar` con un error → arreglarlo → `nuevo tc` → `congelar` → editar test → `validar` con "prueba congelada modificada" → `resultados` → `estado`.
  - Tabla de los 5 comandos.
  - El esquema YAML de REQ, TC, BUG y `config.yaml`, con ejemplos.
  - Los códigos de salida.
  - Las salidas que muestre deben ser las que se obtuvieron de verdad en el Step 2.
- [ ] **Step 4: Commit** `git add Makefile bin README.md && git commit -m "build: binarios multiplataforma, wrapper bin/zoem y README"`

---

## Planes siguientes (fuera de este plan)

- **Plan 2: Excel.** `zoem exportar` / `zoem importar` con excelize: plantilla fusionada embebida, hoja `_zoem` con hashes, fusión a tres bandas y hoja de Trazabilidad (spec §7).
- **Plan 3: Plugin.** `.claude-plugin/plugin.json` y `marketplace.json`, las 8 skills, los agentes `revisor` y `autor-de-tests`, y los hooks (commit → validar; bloqueo de Edit/Write en `resultados.yaml`, `zoem.lock` y `config.yaml`) (spec §5.2, §8).
