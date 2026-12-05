# Zoem v1 completa (plan 2) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Terminar la v1 de Zoem:
- artefactos en `.md` con propiedades;
- historias de usuario con Connextra, Gherkin e INVEST;
- `zoem exportar` a Excel profesional e informe `.md`;
- el plugin de Claude Code (10 skills, 2 agentes, hooks);
- un README completo.

**Architecture:** Sobre el núcleo del plan 1 (`internal/zoem` + `cmd/zoem`):
- La carga pasa de `.yaml` a `.md` con front matter.
- Se añade el tipo `Story`.
- `exportar` construye un `Report` común del que salen el `.xlsx` (excelize) y el `.md`.

El plugin vive en la raíz del repo (`.claude-plugin/`, `skills/`, `agents/`, `hooks/`, `bin/`).

**Tech Stack:** Go 1.26+ · `gopkg.in/yaml.v3` · `github.com/xuri/excelize/v2` · plugin de Claude Code.

**Spec:** `docs/superpowers/specs/2026-12-04-zoem-design.md`. **La §11 (v1.1) manda sobre las secciones anteriores.**

## Global Constraints

- Todo lo de Global Constraints del plan 1 sigue vigente: códigos de salida 0/1/2, mensajes en español, identificadores en inglés, `error:`/`aviso:` + `resultado:`, sin co-autor en los commits y `nix develop -c`.
- **6 comandos:** `nuevo`, `validar`, `estado`, `congelar`, `resultados`, `exportar`. No existe `importar`.
- Extensiones: `REQ/HU/TC/BUG` → `.md`. `resultados.yaml`, `config.yaml` y `zoem.lock` no cambian.
- Front matter: el archivo empieza con una línea `---`, sigue el YAML y termina en la siguiente línea `---`; lo que viene después es el cuerpo libre. La CLI valida solo el front matter, con `KnownFields(true)`. Al escribir, **el cuerpo se conserva intacto**.
- Catálogo nuevo `estado_hu`: Borrador, En revisión, Aprobada, Implementada, Verificada. Config nueva: `historias.max_estimacion` (por defecto 8).
- La lista de términos vagos se compara **sin tildes** contra declaraciones, `quiero`, `para` y escenarios.
- Excel: fuente Arial. Cabeceras con relleno `1F3864` (requisitos), `0B5563` (QA) o `5B2C6F` (historias), texto blanco en negrita, ajuste de línea y bordes finos. Título en la fila 1, subtítulo en la 2, cabeceras en la 4 y datos desde la 5. Paneles inmovilizados bajo la fila 4. Autofiltro. Formato condicional en el estado de ejecución: verde `C6EFCE` para Pass, rojo `FFC7CE` para Fail y amarillo `FFEB9C` para Bloqueado. Los dashboards usan **fórmulas COUNTIF**, nunca valores calculados.
- Las skills se escriben en español, con menos de 120 líneas cada una y frontmatter con `name` y `description`.

## Review Focus

1. **Un `.md` sin front matter o con el `---` de cierre ausente:** error claro con la ruta, no un panic ni que el archivo se ignore. → Task 1.
2. **El cuerpo libre de un `.md` contiene una línea `---`** (por ejemplo, una regla horizontal): solo el primer bloque es front matter. → Task 1.
3. **Un escenario Gherkin con "Y" y "Pero" y con un nombre con tildes**: se acepta, y el `escenario` de un caso coincide aunque cambien las mayúsculas. → Task 2.
4. **Exportar un proyecto vacío o con más de 100 filas:** el libro se genera y las fórmulas cubren todas las filas. → Task 5.
5. **Un hook que bloquea las ediciones del agente no debe bloquear `zoem resultados`**, que escribe con la CLI y no con Edit/Write. → Task 6.

---

### Task 1: Formato `.md` con front matter

**Files:**
- Create: `internal/zoem/markdown.go`, `internal/zoem/markdown_test.go`
- Modify:
  - `internal/zoem/model.go`: quitar `Criteria` de `Requirement`; añadir `Body string \`yaml:"-"\`` a los 4 tipos.
  - `load.go`: lee `*.md`.
  - `ids.go`: crea `.md` con cuerpo `"\n## Notas\n"`.
  - `validate.go`: quitar la regla de criterios del REQ; `fileName` admite `.md`.
  - `lock.go`, `status.go`, si mencionan `.yaml`.
  - Todos los tests, los helpers y `cmd/zoem/testdata/plantillas`: renombrar a `.md`, envolver el YAML en `---` y quitar `criterios` de los REQ.

**Interfaces:**
- Produces:
  - `func splitFrontMatter(data []byte) (front []byte, body string, err error)`. Errores: "falta el bloque de propiedades (---) al inicio" o "falta el '---' que cierra las propiedades".
  - `func writeMarkdown(path string, v any, body string) error`: escritura atómica de `---\n<yaml>---\n<body>`.

- [ ] **Step 1: Tests que fallan**

```go
func TestSplitFrontMatter(t *testing.T) // "---\nid: X\n---\n## Notas\ntexto\n---\nmás" → front "id: X\n", body "## Notas\ntexto\n---\nmás"
func TestSplitFrontMatterMissing(t *testing.T) // "id: X\n" → err contiene "falta el bloque de propiedades"; "---\nid: X\n" → "falta el '---' que cierra"
func TestLoadMarkdownKeepsBody(t *testing.T) // REQ .md con cuerpo → Reqs[0].Body contiene "## Notas"; LoadErrors vacío
func TestLoadMarkdownWithoutFrontMatterIsLoadError(t *testing.T) // "zoem/requisitos/REQ-FUN-001.md" sin --- → LoadErrors con la ruta
func TestNewRequirementWritesMarkdown(t *testing.T) // rel termina en ".md"; el archivo empieza por "---\n" y contiene "## Notas"
```

- [ ] **Step 2: Ejecutar** `nix develop -c go test ./...` → FAIL.
- [ ] **Step 3: Implementar y migrar.** Los tests y fixtures existentes se adaptan al nuevo formato; los nombres y aserciones se mantienen salvo los de `criterios` del REQ, que desaparecen.
- [ ] **Step 4: Ejecutar** `nix develop -c go test -race ./...` → PASS.
- [ ] **Step 5: Commit** `feat: artefactos en .md con propiedades`

---

### Task 2: Historias de usuario

**Files:**
- Create: `internal/zoem/story_test.go`
- Modify:
  - `model.go`: tipo `Story` y campos `Story`/`Scenario` en `TestCase`.
  - `catalog.go`: `estado_hu`.
  - `load.go`: `zoem/historias`; `Config.Stories.MaxEstimate` con valor por defecto 8.
  - `ids.go`: `NewStory`.
  - `validate.go`: reglas de HU y de TC↔HU.
  - `cmd/zoem/nuevo.go`: `nuevo hu --titulo T`.

**Interfaces:**
- Produces:
  - `const StoryDir = "zoem/historias"`
  - `type Story struct`, con `File` y `Body` (`yaml:"-"`) y los campos: `ID id`, `Title titulo`, `As como`, `Want quiero`, `SoThat para`, `Requirements requisitos` ([]string), `Estimate estimacion` (float64), `Priority prioridad` (catálogo `prioridad_req`), `Status estado` (`estado_hu`), `DependsOn depende_de` ([]string), `Scenarios escenarios` (string).
  - `TestCase` añade `Story historia` y `Scenario escenario`.
  - `Config` añade `Stories StoriesConfig \`yaml:"historias"\`` con `MaxEstimate float64 \`yaml:"max_estimacion"\``.
  - `func scenarioNames(s string) []string`: nombres de las líneas `Escenario: <nombre>` (sin distinguir mayúsculas, recortados).
  - `func NewStory(root, title string) (string, error)`: `HU-NNN`, estado Borrador.
  - `Project.Stories []Story`.

**Reglas de HU** (Error salvo que se indique otra cosa):
- **Siempre:**
  - `id`, `titulo` y `estado` presentes;
  - el ID cumple `^HU-\d{3}$` y coincide con el nombre del archivo;
  - catálogos;
  - cada `requisitos[i]` existe ("apunta a un requisito inexistente");
  - cada `depende_de[i]` existe.
- **Si el estado no es Borrador:**
  - Connextra: falta `como`, `quiero` o `para`.
  - `requisitos` no vacío.
  - `estimacion` > 0 ("INVEST-Estimable: falta estimación").
  - Al menos un escenario ("INVEST-Testeable: sin escenarios").
  - Cada escenario contiene DADO, CUANDO y ENTONCES ("escenario '<n>' sin Dado/Cuando/Entonces"). Se parten los escenarios por las líneas `Escenario:`; Y y Pero se aceptan.
- **Avisos:**
  - `estimacion` > `max_estimacion` → "INVEST-Small: estimación N > M; dividir la historia".
  - `depende_de` no vacío → "INVEST-Independiente: depende de …".
  - Términos vagos en `quiero`, `para` o `escenarios`.

**Reglas de TC↔HU** (Error):
- `historia` presente pero inexistente → "apunta a una historia inexistente".
- `escenario` presente sin `historia` → "escenario sin historia".
- `escenario` que no está en `scenarioNames(historia)` (sin distinguir mayúsculas) → "escenario inexistente en HU-X: <n>".
- La historia no incluye el `requisito` del caso → "HU-X no cubre REQ-Y".

Además: término vago **sin tildes** (corrige un menor diferido del plan 1).

- [ ] **Step 1: Tests que fallan.** Un `TestStoryRules` de tabla con un caso por regla, usando un `validStory(id, status string, reqs ...string)` con `escenarios` = "Escenario: Login válido\n  DADO x\n  CUANDO y\n  ENTONCES z\n  Y w\n  PERO v". Además:

```go
func TestScenarioNames(t *testing.T) // "Escenario: Login válido\n...\nescenario: Otro" → ["Login válido","Otro"]
func TestTCScenarioMatchIgnoresCase(t *testing.T) // TC escenario "login VÁLIDO" vs "Login válido" → sin error (normalize en ambos)
func TestVagueTermIgnoresAccents(t *testing.T) // declaración "…deberá responder rapido" → aviso "término vago: rápido"
func TestNuevoHu(t *testing.T) // cmd: nuevo hu --titulo Login → "creado: zoem/historias/HU-001.md"
```

- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Implementar.** **Step 4: Ejecutar** `nix develop -c go test -race ./...` → PASS.
- [ ] **Step 5: Commit** `feat: historias de usuario (Connextra, Gherkin, INVEST)`

---

### Task 3: Las historias en las fases, el congelado y el estado

**Files:**
- Modify: `internal/zoem/lock.go`, `validate.go` (fase), `status.go`, `cmd/zoem/estado.go`
- Test: casos nuevos en `lock_test.go`, `phase_test.go`, `status_test.go`

**Reglas:**
- `Freeze` añade al lock el `.md` de la historia de cada TC del alcance. Precondición: si el TC tiene `historia`, esa historia está en Aprobada, Implementada o Verificada ("HU-X no está aprobada").
- `checkLock`: si cambia un archivo de `zoem/historias/` → Error con el ID de la HU, "historia modificada tras congelar: volver a aprobar y congelar".
- Fase `pruebas`: las HU cuyos `requisitos` tocan el alcance están Aprobadas o posteriores → "fase pruebas: HU-X no está aprobada".
- Fase `construir`: cada escenario de esas HU tiene al menos un TC con `historia`+`escenario` → "INVEST-Testeable: el escenario '<n>' de HU-X no tiene caso de prueba".
- `StatusRow` añade `Stories int`, el número de HU que referencian el REQ. `estado` imprime la columna `HU` después de `ESTADO`.

- [ ] **Step 1: Tests que fallan:** `TestFreezeIncludesStory`, `TestValidateDetectsModifiedStory`, `TestPhaseTestsNeedsApprovedStories`, `TestPhaseBuildEveryScenarioHasCase` y `TestStatusCountsStories`.
- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Implementar.** **Step 4: Ejecutar** → PASS.
- [ ] **Step 5: Commit** `feat: historias en congelado, fases y estado`

---

### Task 4: `Report` común y `exportar --formato md`

**Files:**
- Create: `internal/zoem/report.go`, `internal/zoem/report_test.go`, `cmd/zoem/exportar.go`, `cmd/zoem/exportar_test.go`

**Interfaces:**
- Produces:
  - `type Report struct { Project string; Generated time.Time; Reqs, Stories, Cases, Defects, Trace [][]string }`. Cada fila es una lista de celdas en el orden de las columnas de abajo.
  - `func BuildReport(p *Project, now time.Time) Report`
  - `func WriteMarkdownReport(w io.Writer, r Report) error`
  - Variables de cabeceras: `ReqHeaders`, `StoryHeaders`, `CaseHeaders`, `DefectHeaders`, `TraceHeaders`.

**Columnas (textos exactos):**
- **ReqHeaders (20):** ID Único · Tipo (Funcional / No Funcional / Interfaz) · Título del Requisito · Versión y Fecha · Estado · Fuente / Stakeholder · Necesidad de Negocio · Declaración del Requisito · Actores · Precondiciones · Postcondiciones · Prioridad (MoSCoW) · Riesgo · Estabilidad · Esfuerzo Estimado (Horas / Puntos) · Trazabilidad / Dependencias · Método de Verificación · Criterios de Aceptación (Dado / Cuando / Entonces) · Atributos de Calidad Asociados (ISO 25010) · Restricciones y Observaciones.
  - "Versión y Fecha" = `v<version> - <fecha>`.
  - Trazabilidad = `Origen: … | Depende de: … | Historias: … | Casos de Prueba: …`; las historias y los casos se calculan.
  - Criterios = los escenarios de las HU que lo referencian, separados por una línea en blanco.
  - Las listas se unen con ", ".
- **StoryHeaders (12):** ID HU · Título · Como (Rol) · Quiero (Acción) · Para (Beneficio) · Requisitos Asociados · Escenarios (Gherkin) · Estimación (Puntos) · Prioridad · Estado · Depende de · Casos de Prueba.
- **CaseHeaders (18):** ID Caso de Prueba · ID Requisito Asociado · Módulo / Funcionalidad · Título del Caso de Prueba · Objetivo de la Prueba · Nivel de Prueba · Tipo de Prueba · Prioridad · Precondiciones · Datos de Entrada (Test Data) · Pasos de Ejecución (Numerados) · Resultado Esperado · Resultado Obtenido · Estado de Ejecución · ID Defecto / Bug Asociado · Responsable (Tester) y Fecha · Evidencias y Observaciones · Historia y Escenario.
  - Pasos = "1. …\n2. …".
  - Si el caso no tiene resultado, Estado = "Pendiente".
  - Defecto = IDs de los BUG cuyo `caso` es este TC.
  - Responsable y Fecha = `responsable — fecha`.
  - Historia y Escenario = `HU-X: <escenario>`.
- **DefectHeaders (8):** ID Defecto · ID Caso de Prueba Fallido · Resumen del Error · Pasos para Reproducir · Severidad · Prioridad · Estado del Bug · Responsable.
- **TraceHeaders (9):** ID Requisito · Título · Prioridad · Estado · Historias · Casos de Prueba · Pass · Fail · Cubierto. Cubierto = "Sí" si tiene ≥1 caso y todos sus casos están en Pass; si no, "No".

**`WriteMarkdownReport`:**
- Encabezado `# Informe Zoem — <proyecto>` y `Generado: <fecha>`.
- `## Resumen` con conteos.
- Una tabla Markdown por sección: Requisitos (solo ID, Título, Estado, Prioridad, Verificación, Historias, Casos; la tabla de 20 columnas no se lee en `.md`), Historias, Casos, Defectos y Trazabilidad.
- En las celdas, los saltos de línea se escriben como `<br>` y los `|` se escapan.

**`cmd exportar [--formato xlsx|md] [-o ruta]`:**
- Por defecto `xlsx` y `-o zoem/zoem.xlsx`; con `md`, `zoem/informe.md`.
- Usa `requireReadable` y escribe `exportado: <ruta>`.
- Un formato desconocido → exit 2.

- [ ] **Step 1: Tests que fallan:**
  - `TestBuildReportDerivesCriteriaAndTrace`: un REQ con una HU de 1 escenario y un TC Pass → la columna 18 del REQ contiene "Escenario:"; la fila de Trazabilidad tiene Historias "HU-001", Pass "1" y Cubierto "Sí".
  - `TestBuildReportEmptyProject`: sin artefactos → todas las tablas vacías y sin panic.
  - `TestMarkdownReportEscapes`: `|` → `\|`, `\n` → `<br>`.
  - `TestExportarMd` en cmd: `exportar --formato md` → existe `zoem/informe.md`, contiene "## Trazabilidad" y exit 0.
  - `TestExportarBadFormat`: exit 2.
- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Implementar.** **Step 4: Ejecutar** → PASS.
- [ ] **Step 5: Commit** `feat: zoem exportar --formato md`

---

### Task 5: `exportar --formato xlsx`

**Files:**
- Create: `internal/zoem/xlsx.go`, `internal/zoem/xlsx_test.go`
- Modify: `cmd/zoem/exportar.go`, `go.mod` (`go get github.com/xuri/excelize/v2`)

**Interfaces:**
- Produces: `func WriteXLSX(path string, r Report, catalogs map[string][]string) error`.

**Hojas, en este orden:**
1. **"Portada e Instrucciones":**
   - Título "Especificación de Requisitos y Pruebas — ISO/IEC/IEEE 29148 y 29119-3".
   - Control documental: Proyecto, Fecha de generación, Estándares y "Generado por Zoem desde zoem/*.md; edite los .md, no este libro".
   - Reglas de redacción: deberá; verificable; sin ambigüedad, singular; trazable; Connextra + Gherkin + INVEST.
   - Catálogos: tabla Atributo | Valores, una fila por catálogo, con los valores unidos por " · ".
2. "Matriz ISO 29148" (`1F3864`)
3. "Historias de Usuario" (`5B2C6F`)
4. "Casos de Prueba ISO 29119" (`0B5563`)
5. "Registro de Defectos (Bugs)" (`0B5563`)
6. "Trazabilidad" (`1F3864`)
7. **"Dashboard":** bloques con COUNTIF sobre las columnas de estado y prioridad de cada hoja, con rango de la fila 5 a `max(100, n+4)`:
   - requisitos por estado y por prioridad;
   - historias por estado;
   - casos por estado de ejecución;
   - defectos abiertos por severidad (COUNTIFS con estado ≠ "Cerrado").
   - Además, totales y "% cubiertos" = COUNTIF(Trazabilidad!I, "Sí") / total.

En cada hoja de datos:
- título en A1 y subtítulo en A2;
- cabeceras en la fila 4 con el estilo de Global Constraints;
- anchos de columna: 14 para los ID, 40 para los textos largos y 18 para el resto;
- `SetPanes` inmovilizado bajo la fila 4;
- `AutoFilter` desde A4 hasta la última columna y fila;
- formato condicional en la columna "Estado de Ejecución".

Se borra la hoja "Sheet1" por defecto.

- [ ] **Step 1: Tests que fallan.** Abrir el archivo con `excelize.OpenFile`.
  - `TestWriteXLSXSheetsAndHeaders`: los nombres de hoja en orden; `GetCellValue("Matriz ISO 29148","A4") == "ID Único"`; la cabecera de la columna 18 de Casos == "Historia y Escenario"; un dato en A5.
  - `TestWriteXLSXDashboardFormulas`: alguna celda de Dashboard tiene `GetCellFormula` que contiene "COUNTIF". `CalcCellValue` del total de requisitos == número de REQ.
  - `TestWriteXLSXManyRows`: 120 requisitos → el rango de la fórmula llega a la fila 124 o más.
  - `TestWriteXLSXEmpty`: Report vacío → el archivo se abre sin error.
  - `TestExportarXlsx` en cmd: el archivo por defecto existe.
- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Implementar.** **Step 4: Ejecutar** `nix develop -c go test -race ./...` → PASS.
- [ ] **Step 5: Commit** `feat: zoem exportar a Excel profesional`

---

### Task 6: Plugin: manifiestos, hooks y agentes

**Files:**
- Create: `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, `hooks/hooks.json`, `agents/revisor.md`, `agents/autor-de-tests.md`, `tests/plugin_test.go` (package `plugin_test`; solo lee archivos)

**Contenido:**
- **plugin.json:** `name: "zoem"`, versión `0.1.0`, descripción con la línea de foco, autor `Davfyx07`, licencia MIT.
- **marketplace.json:** un marketplace `zoem` con el plugin `zoem` en `source: "./"`.
- **hooks.json:**
  1. PreToolUse sobre Bash con `if: "Bash(git commit*)"` → `"${CLAUDE_PLUGIN_ROOT}/bin/zoem" validar 1>&2 || exit 2`.
  2. PreToolUse sobre Edit y Write para `zoem/resultados.yaml`, `zoem/zoem.lock` y `zoem/config.yaml` → `echo 'zoem: ese archivo solo lo escribe la CLI (zoem resultados/congelar) o una persona' >&2; exit 2`.

  La sintaxis exacta (si `Edit(...)` cubre Write) se toma de la documentación de hooks.
- **agents/revisor.md:**
  - Herramientas `Read, Grep, Glob`.
  - Recibe una lente, rutas a los artefactos y la constitución, nunca la conversación.
  - Lentes: ambigüedad/singularidad, INVEST, zoom-out/YAGNI, crítico de diseño, comprensión y diff contra requisitos.
  - Salida: hallazgos Bloqueante/Mayor/Menor con archivo:línea y evidencia.
  - Prohibido elogiar.
- **agents/autor-de-tests.md:**
  - Herramientas `Read, Grep, Glob, Write, Edit, Bash`.
  - Escribe casos (`zoem nuevo tc`) y tests de aceptación que **fallan**, a partir de los escenarios.
  - Un archivo de test por caso, con el ID en el nombre del test.
  - Prohibido leer el código de implementación; solo requisitos, historias, diseño y contratos.

- [ ] **Step 1: Test que falla** `tests/plugin_test.go`:
  - `TestPluginManifestsAreValidJSON`: los 3 JSON parsean; `plugin.json` tiene name "zoem".
  - `TestAgentsHaveFrontmatter`: cada `agents/*.md` tiene `name`, `description` y `tools`.
- [ ] **Step 2: Ejecutar** → FAIL. **Step 3: Escribir los archivos.**
- [ ] **Step 4: Ejecutar** `nix develop -c go test ./...` → PASS. Si existe, `claude plugin validate .` → sin errores.
- [ ] **Step 5: Commit** `feat: plugin (manifiestos, hooks, agentes)`

---

### Task 7: Las 10 skills

**Files:**
- Create: `skills/<nombre>/SKILL.md` para `requisitos`, `historias`, `diseno`, `ui`, `pruebas`, `plan`, `construir`, `revisar`, `desplegar` y `dev`.
- Test: añadir `TestSkillsFrontmatterAndSize` a `tests/plugin_test.go`: cada SKILL tiene `name` igual a la carpeta, `description` no vacía y menos de 120 líneas.

**Contenido mínimo de cada skill** (spec §8 + §11; el texto es libre y en español). Cada una termina diciendo cuál es la siguiente skill:
- **requisitos:**
  - Levantamiento: una pregunta a la vez sobre problema, actores, qué hace, flujos con errores, flujo de datos y datos sensibles, reglas, no funcionales, interfaces, restricciones y qué queda fuera.
  - Devuelve lo entendido por bloques.
  - Escribe `zoem/vision.md` con NN-xx.
  - Crea `zoem/constitucion.md` (modo de revisión) si no existe.
  - Usa `zoem nuevo req`; versión 0.x.
  - Revisor con la lente de ambigüedad.
  - Con el visto bueno: Aprobado y 1.0.
  - Puerta: `zoem validar`.
- **historias:**
  - Deriva HU de los requisitos aprobados con `zoem nuevo hu`.
  - Connextra.
  - Escenarios Gherkin con nombre.
  - INVEST: dividir si la estimación es mayor que el máximo.
  - Revisor con la lente INVEST.
  - Con el visto bueno: Aprobada.
  - Puerta: `zoem validar`.
- **diseno:**
  - Debate de arquitectura y tecnologías con el usuario: 2–3 alternativas por decisión, escalera de ponytail, recomendación y el usuario decide.
  - ADR en `zoem/decisiones/`.
  - Diseño técnico y contratos (pregunta el formato si no se deduce: OpenAPI, AsyncAPI, GraphQL o proto).
  - Convención de nombres y linter en la constitución.
  - Revisor con las lentes zoom-out y crítico.
- **ui:**
  - Solo si hay interfaz.
  - Pregunta qué skill de diseño usar (p. ej. apple-design, impeccable, frontend-design, minimalist-ui).
  - Genera `zoem/ui/propuesta.html` autocontenido con 2–3 direcciones e insignias de contraste WCAG calculadas en JS.
  - Lo abre con `xdg-open` (o `open` en macOS).
  - Itera por chat.
  - Tokens elegidos en `zoem/ui/DESIGN.md`.
  - Nota sobre la licencia de SF y el uso de `system-ui`.
- **pruebas:**
  - Configura `zoem/config.yaml` (`pruebas.comando` según el stack, con JUnit).
  - Lanza el agente `autor-de-tests` por cada historia aprobada.
  - Revisor de cobertura.
  - `zoem validar --fase pruebas --req …`.
  - `zoem congelar --req …`.
  - Volver a congelar exige aprobación explícita del usuario en el chat.
- **plan:** tareas pequeñas en `zoem/plan/<feature>.md`, con front matter `requisitos: [...]`. Cada tarea apunta a su HU, escenario o TC y lleva un comando de verificación.
- **construir:**
  - Por tarea: escalera de ponytail (7 peldaños) → TDD rojo-verde-refactor → hacer pasar las pruebas congeladas sin tocarlas.
  - Documentación obligatoria: godoc/TSDoc, README de módulo y contrato.
  - Bugs a la causa raíz.
  - `zoem resultados` → `zoem validar --fase construir`.
  - Nada se da por terminado sin evidencia.
- **revisar:**
  - Revisor limpio sobre el diff, contra requisitos, historias y constitución.
  - Drift entre docs y código.
  - `zoem validar --fase revisar`.
  - Estado Implementado → Verificado (versión sin cambios).
  - `zoem exportar` (xlsx y md).
- **desplegar:** checklist según el destino de la constitución, smoke tests y nota de versión.
- **dev:**
  - 3–5 preguntas.
  - `zoem/rapido/<tema>.md` con checklist de criterios.
  - Arquitectura y UI solo si hacen falta.
  - TDD obligatorio.
  - Revisor del diff.
  - Sin matriz ISO, congelado ni Excel.
  - Promoción al modo completo si crece.

- [ ] **Step 1: Test que falla** (`TestSkillsFrontmatterAndSize`, sin skills todavía) → FAIL.
- [ ] **Step 2: Escribir las 10 skills.** **Step 3: Ejecutar** → PASS.
- [ ] **Step 4: Commit** `feat: las 10 skills del ciclo de vida`

---

### Task 8: README completo y verificación final

**Files:**
- Modify: `README.md` (reescrito)
- Create: `LICENSE` (MIT)

**Estructura del README:**
1. Qué es Zoem y para qué sirve (la línea de foco y la cadena Visión → REQ → HU → TC → código).
2. Requisitos e instalación:
   - compilar (`nix develop`, `make dist`, o `go build` sin Nix);
   - instalar el plugin en Claude Code (`claude plugin marketplace add <ruta>` + `claude plugin install zoem@zoem`).
3. Inicio rápido: el flujo completo con las skills (`/zoem:requisitos` → … → `/zoem:revisar`) y el modo rápido `/zoem:dev`.
4. Las 10 skills: qué hace cada una, qué produce y su puerta de salida.
5. La CLI: los 6 comandos con opciones, ejemplos **reales** y códigos de salida.
6. Archivos y formato: los `.md` con propiedades, con ejemplos de REQ, HU, TC y BUG; `config.yaml`; `resultados.yaml`; `zoem.lock`.
7. Reglas de calidad: integridad, fases, INVEST, ambigüedad y protección contra trampas.
8. Excel e informe.
9. Desarrollo del propio Zoem: tests, estructura del repo y planes.
10. Limitaciones conocidas y hoja de ruta (los menores diferidos, Windows, CI hermético y plantilla `.xlsx` propia).

- [ ] **Step 1: Recorrido real** en un proyecto temporal con `bin/zoem`: nuevo req → nuevo hu → validar → nuevo tc → congelar → resultados → estado → exportar (md y xlsx). Guardar la salida.
- [ ] **Step 2: Escribir el README** con esa salida real.
- [ ] **Step 3: Verificación** `nix develop -c sh -c 'go test -race -count=1 ./... && go vet ./... && test -z "$(gofmt -l .)" && make dist'` → todo OK.
- [ ] **Step 4: Commit** `docs: README completo`
