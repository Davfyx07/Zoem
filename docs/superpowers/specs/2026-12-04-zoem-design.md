# Zoem — Documento de diseño (v1)

- **Fecha:** 2026-12-04
- **Estado:** borrador, pendiente de aprobación
- **Nombre:** Zoem (el nombre de la gata del autor; no es un acrónimo)

---

## 1. Intención

Zoem es un **plugin de Claude Code** que lleva un proyecto de software por todo su ciclo de vida, **desde la idea hasta el código verificado y desplegado**, con **requisitos que se pueden trazar hasta sus pruebas**. La meta es hacer software de calidad sin gastar tokens de más.

Se apoya en tres ideas probadas:
- **dark-memory-mcp:** el bucle "promesa → entrega → verificación" y la persistencia del trabajo.
- **Elephant-Goldfish Model (Google):** el agente que tiene el contexto no revisa su propio trabajo; lo revisan agentes con contexto limpio.
- **Prácticas de ingeniería:** requisitos ISO/IEC/IEEE 29148 (≈ EARS), pruebas ISO/IEC/IEEE 29119-3, TDD, y la escalera de ponytail (antes de escribir código, preguntarse si hace falta y si ya existe).

**Foco en una línea:** *llevar un proyecto de la idea al código verificado, con requisitos trazables a tests.* Todo lo que no sirva a esa línea queda fuera.

## 2. Objetivos, no-objetivos y anti-objetivos

**Objetivos (v1)**
1. Guiar con skills las fases: requisitos → diseño (técnico y, si hay interfaz, visual) → pruebas → plan → construcción → revisión → despliegue.
2. Que los requisitos y los casos de prueba vivan como archivos de texto en el repo del proyecto, con el esquema de las plantillas ISO del autor.
3. Que la validación sea determinista: una CLI en Go (`zoem`) comprueba el esquema, los catálogos, los IDs y la trazabilidad, y bloquea si algo falla.
4. Que las pruebas de aceptación se escriban **antes** del código, las escriba un agente que no ve la implementación y queden **congeladas** (con hash) antes de implementar.
5. Que los resultados de las pruebas salgan del runner de tests (JUnit XML), nunca de lo que diga el agente.
6. Un Excel único con el formato de las plantillas, que se genera desde los archivos y deja **importar** las ediciones manuales.
7. Que en la fase de construcción se apliquen la escalera de ponytail, TDD, la causa raíz en los bugs y la verificación antes de dar algo por terminado.
8. Documentación obligatoria y revisada: requisitos, decisiones (ADR), contrato de cada interfaz, documentación de los símbolos públicos y un README por módulo.

**No-objetivos (v1)**
- Otros proveedores de modelos (solo Claude, dentro de Claude Code).
- Base de datos de memoria. La memoria es el repo: los artefactos más `zoem estado`.
- Servidor MCP, interfaz web y llamadas propias a APIs de LLM.
- Windows (primero Linux, luego macOS) y la distribución pública. En v1 se instala en local.
- Añadir, reordenar o borrar columnas de las plantillas. Sí se pueden cambiar estilos y catálogos.

**Anti-objetivos (cosas que harían fracasar el proyecto aunque funcione)**
- Crecer sin foco como dark-memory. **Tope: 7 comandos en la CLI.** Para añadir un octavo hay que quitar otro o justificarlo por escrito con el requisito al que sirve.
- Que el agente pueda marcar como superada una prueba que no ejecutó.
- Documentación que se contradice con el código y nadie lo comprueba.
- Gastar tokens fijos en cada sesión (definiciones de tools cargadas, skills largas).

## 3. Restricciones

- Host: Claude Code. Un plugin con `skills/`, `agents/`, `hooks/` y `bin/`; Claude Code mete `bin/` en el PATH de Bash mientras el plugin está activo.
- CLI en Go. Dependencias externas: `github.com/xuri/excelize/v2` (Excel) y `gopkg.in/yaml.v3` (YAML). Todo lo demás con la librería estándar: subcomandos con `flag`, JUnit con `encoding/xml`, hashes con `crypto/sha256`.
- Entorno de desarrollo en NixOS: `flake.nix` con un devShell que trae Go (Go no está instalado en el sistema).
- Idioma: la documentación, los mensajes de la CLI, los nombres de los comandos y las claves de los YAML van en español. Los identificadores del código Go van en inglés, según la convención oficial de Go. *(Decisión mía)*
- Las skills tienen que ser cortas. Lo detallado va en archivos de referencia que se leen solo cuando hacen falta.

## 4. Enfoques considerados

| | Enfoque | Ventaja | Inconveniente |
|---|---|---|---|
| A | Plugin solo con skills, agentes y hooks, sin binario (como EGM) | No hay que programar un motor | La trazabilidad y el Excel quedarían en manos del modelo, que ya cometió errores en las propias plantillas |
| **B** | **Plugin + una CLI pequeña en Go para lo determinista** | Cero tokens fijos (la CLI se llama por Bash), validación fiable, Excel con estilos y listas | Hay que mantener un binario |
| C | Servidor MCP completo (como dark-memory) | Las tools quedan integradas | Mucho código y tokens fijos en cada sesión; es el camino que llevó a dark-memory a 81 tools |

**Elegido: B** (por el autor, 2026-12-04). Go porque `excelize` lee y escribe `.xlsx` conservando estilos, listas desplegables y formato condicional, que es justo lo que hace falta para ir y volver con las plantillas.

## 5. Artefactos en el proyecto del usuario

Todo lo de Zoem vive bajo `zoem/` en la raíz del proyecto donde se usa:

```
zoem/
  constitucion.md              # estándares del proyecto (ver §8)
  vision.md                    # resultado del levantamiento: problema, actores, flujos, flujo de datos, necesidades NN-xx
  config.yaml                  # comando de tests (obligatorio para `resultados`) + catálogos ajustados (opcional)
  requisitos/REQ-FUN-001.yaml  # un archivo por requisito
  pruebas/TC-FUN-001-A.yaml    # un archivo por caso de prueba (solo la especificación)
  defectos/BUG-001.yaml        # un archivo por defecto
  resultados.yaml              # ejecución de las pruebas; solo lo escriben `zoem resultados` e `importar`
  zoem.lock                    # hashes de las pruebas congeladas; solo lo escribe `zoem congelar`
  decisiones/ADR-001-<slug>.md # decisiones de arquitectura
  diseno/<feature>.md          # diseño técnico
  diseno/contratos/            # OpenAPI / AsyncAPI / GraphQL SDL / .proto
  ui/DESIGN.md                 # solo si hay interfaz: tokens de color, tipografía, espaciado
  plan/<feature>.md            # tareas con casillas
  plantilla.xlsx               # opcional: plantilla propia (si no, la que trae el binario)
  zoem.xlsx                    # lo genera `zoem exportar`
```

No hay archivo de "estado" aparte: **el estado se calcula** a partir de los artefactos con `zoem estado`. *(Decisión mía: así no hay una segunda fuente de verdad que se desincronice.)*

### 5.1 Esquemas

Las claves de los YAML son las columnas de las plantillas del autor (`~/Descargas/Plantilla_Requisitos_ISO_29148.xlsx` y `Plantilla_Pruebas_ISO_29119.xlsx`).

**Requisito** (`requisitos/REQ-<TIPO>-<NNN>.yaml`), las 20 columnas de la matriz ISO 29148:

```yaml
id: REQ-FUN-001
tipo: Funcional                 # Funcional | No Funcional | Interfaz  → prefijo FUN | NFR | INT
titulo: Autenticación multifactor
version: "0.1"                  # 0.x = preliminar; "1.0" = visto bueno del usuario; cambios aprobados después → 1.1, 1.2…
fecha: 2026-12-04               # versión + fecha = columna "Versión y Fecha"
estado: Borrador                # Borrador | En revisión | Aprobado | Implementado | Verificado
fuente: Oficial de Seguridad
necesidad: "NN-01: Solo personal autorizado accede a módulos transaccionales"
declaracion: "Cuando un usuario registrado ingrese credenciales válidas y un OTP vigente, el Sistema deberá autenticar su identidad."
actores: [Usuario Registrado, Servicio de Identidad]
precondiciones: ...
postcondiciones: ...
prioridad: Must Have            # Must Have | Should Have | Could Have | Won't Have
riesgo: Alto                    # Alto | Medio | Bajo
estabilidad: Alta               # Alta | Media | Baja
esfuerzo: 16                    # horas o puntos
origen: [NN-01, BR-SEC-02]      # trazabilidad hacia atrás
depende_de: [REQ-NFR-001]
verificacion: Prueba            # Prueba | Inspección | Análisis | Demostración
criterios: |
  DADO que ...
  CUANDO ...
  ENTONCES ...
calidad: [Seguridad (Autenticidad)]   # ISO 25010
observaciones: ...
```

La **trazabilidad hacia adelante** (qué casos de prueba cubren el requisito) **no se guarda en el requisito**: se calcula a partir del campo `requisito` de cada caso. Así se elimina el error de las plantillas originales, donde los dos lados apuntaban a IDs distintos. *(Decisión mía)*

**Caso de prueba** (`pruebas/TC-<TIPO>-<NNN>-<LETRA>.yaml`). Solo la parte de especificación de las 17 columnas ISO 29119-3:

```yaml
id: TC-FUN-001-A                # deriva del requisito + una letra
requisito: REQ-FUN-001
modulo: Autenticación / Login
titulo: Inicio de sesión exitoso con OTP
objetivo: ...
nivel: Sistema                  # Unitaria | Integración | Sistema | Aceptación
tipo: Funcional                 # Funcional | Seguridad | Rendimiento | Usabilidad | Regresión
prioridad: Alta                 # Alta | Media | Baja
precondiciones: ...
datos: ...
pasos: ["Navegar a /login", "..."]
esperado: ...
automatizada: true
archivo: tests/acceptance/login_test.go   # obligatorio si automatizada: true
```

**Resultados** (`resultados.yaml`). Las columnas de ejecución van separadas de la especificación para que congelar una prueba no choque con ejecutarla:

```yaml
TC-FUN-001-A:
  estado: Aprobado / Pass       # Pendiente | En Ejecución | Aprobado / Pass | Fallido / Fail | Bloqueado
  obtenido: "ok (0.64s)"
  responsable: zoem resultados  # o el nombre de quien la ejecutó a mano
  fecha: 2026-12-04T21:00:00-05:00
  fuente: junit:reports/junit.xml   # o "excel" en pruebas manuales
  evidencias: ...
```

**Defecto** (`defectos/BUG-<NNN>.yaml`), las 8 columnas del registro: `id, caso, resumen, pasos, severidad (Crítica|Alta|Media|Baja), prioridad, estado (Abierto|En Corrección|Listo para Retest|Cerrado), responsable`. La columna "ID Defecto" del caso de prueba se calcula a partir de `caso`.

**Catálogos:** de serie son los valores exactos de las plantillas, incluidos textos como `Aprobado / Pass`. `zoem/config.yaml` puede sustituir la lista de cualquier catálogo.

**`zoem/config.yaml`:**

```yaml
pruebas:
  comando: "gotestsum --junitfile zoem/.junit.xml ./..."   # lo define la skill `pruebas` según el stack
  junit: zoem/.junit.xml
catalogos:            # opcional
  prioridad_req: [Must Have, Should Have, Could Have, Won't Have]
```

### 5.2 Protección contra trampas (opción A, elegida por el autor)

El enemigo previsto es un agente **descuidado**, no uno malicioso. Las barreras:

1. **Hooks PreToolUse** que bloquean (exit 2) la edición directa de `zoem/resultados.yaml`, `zoem/zoem.lock` y `zoem/config.yaml` con Edit o Write. Esos archivos solo cambian con la CLI o a mano por el usuario. *(Al construir: verificar si un `if: "Edit(ruta)"` cubre también Write, o si hacen falta dos reglas.)*
2. **`zoem resultados` ejecuta los tests él mismo** (§6) en lugar de aceptar un JUnit escrito por el agente.
3. **Volver a congelar exige la aprobación del usuario en el chat.** La skill lo pide explícitamente, `congelar` muestra el diff respecto al lock anterior y el cambio queda visible en el diff de git de `zoem.lock`.
4. Las pruebas congeladas que se modifican las detecta el hash, y `validar` bloquea el commit.

**Límite aceptado:** un agente decidido podría saltárselo escribiendo los archivos con `sed` desde Bash. La versión hermética es ejecutar los tests en CI (fuera de la máquina del agente) y se deja para cuando Zoem se publique.

## 6. La CLI `zoem` (7 comandos, tope fijo)

Salida en español, en texto corto y fácil de buscar con grep. Códigos de salida: `0` todo bien, `1` errores de validación, `2` error de uso o de lectura/escritura. Las carpetas de `zoem/` se crean cuando hacen falta, sin comando `init`, y la plantilla Excel va dentro del binario (`go:embed`). *(Decisión mía)*

| Comando | Qué hace | Requisito al que sirve |
|---|---|---|
| `zoem nuevo req --tipo FUN\|NFR\|INT` · `nuevo tc --req <REQ>` · `nuevo bug --caso <TC>` | Reserva el siguiente ID libre y crea el archivo con su esqueleto. Crea con `O_EXCL` y reintenta con el siguiente número, así dos agentes en paralelo nunca chocan | Obj. 2 |
| `zoem validar [--fase F] [--req R]` | Ejecuta las reglas de §6.1. `--fase` añade las condiciones de entrada de esa fase y `--req` limita el alcance | Obj. 3 |
| `zoem estado [--req R]` | Tabla por requisito: estado declarado, nº de casos, si están congelados, pass/fail y siguiente paso sugerido. Marca las contradicciones | Obj. 1, 3 |
| `zoem congelar [--req R]` | Exige requisitos `Aprobado`. Guarda en `zoem.lock` el sha256 del requisito, de cada caso y de su `archivo`, y muestra qué cambió respecto al lock anterior. Convención: **un archivo de test de aceptación por caso**, para no tener que analizar cada lenguaje y para que añadir un caso no "modifique" los ya congelados *(decisión mía)* | Obj. 4 |
| `zoem resultados` | **Ejecuta** el comando de tests de `zoem/config.yaml`, lee el JUnit XML que este genera y actualiza `resultados.yaml`. No acepta un archivo JUnit desde fuera: antes de ejecutar borra el JUnit anterior, y después exige que el nuevo sea más reciente que el inicio de la ejecución | Obj. 5 |
| `zoem exportar [-o zoem/zoem.xlsx]` | Genera el libro único (§7) | Obj. 6 |
| `zoem importar [zoem/zoem.xlsx]` | Aplica las ediciones manuales a los YAML, con validación y detección de conflictos (§7) | Obj. 6 |

### 6.1 Reglas de `validar`

Las reglas se dividen en dos grupos para que el hook de commit no bloquee el trabajo normal. Un requisito aprobado que todavía no tiene casos, o un test de aceptación en rojo durante `construir`, son estados esperados, no errores. *(Decisión mía)*

**Integridad: siempre se comprueban, también en el hook de commit (exit 1):**
- YAML que no se puede leer o con campos obligatorios vacíos.
- Valor fuera de su catálogo.
- El ID no coincide con el nombre del archivo, o está duplicado.
- `declaracion` sin "deberá".
- `criterios` sin Dado, Cuando y Entonces.
- Un caso apunta a un requisito que no existe.
- Un defecto apunta a un caso que no existe.
- Un caso automatizado sin `archivo`, o con un `archivo` que no existe.
- Un hash de `zoem.lock` que no coincide: "prueba congelada modificada" o "requisito modificado tras congelar". Para cambiarlo hay que volver a aprobar y a congelar.
- Un requisito `Verificado` con algún caso que no está en Pass.
- Un resultado Pass de un caso automatizado sin `fuente: junit:`.

**Ciclo de vida: solo con `--fase` (exit 1):**
- `pruebas`: los requisitos del alcance están `Aprobado` o en un estado posterior.
- `construir`: cada requisito del alcance tiene al menos un caso y todos están congelados.
- `revisar`: todos los casos automatizados del alcance están en Pass, ningún caso está en Fail sin defecto asociado y no hay defectos `Crítica` o `Alta` abiertos.

**Avisos (no bloquean nunca):**
- Más de un "deberá" en una declaración (posible requisito no singular).
- `verificacion` distinta de `Prueba` pero con casos automatizados, o igual a `Prueba` pero sin casos.
- Palabras vagas en la declaración: rápido, amigable, robusto, eficiente, etc.
- Un caso automatizado sin resultado.

**Alcance por funcionalidad:** el ciclo se recorre **una vez por funcionalidad**, no una vez por proyecto. `--req` acepta una lista (`--req REQ-FUN-001,REQ-FUN-002`). La lista de cada funcionalidad la declara su archivo de diseño o de plan en el front matter (`requisitos: [...]`), y las skills la pasan a la CLI. Sin `--req`, el alcance es todo el proyecto. Así los borradores de la funcionalidad 2 no bloquean la 1. *(Decisión mía)*

Las reglas semánticas que una máquina no puede comprobar bien ("¿es de verdad un solo requisito?", "¿el nombre se entiende?") son trabajo del agente `revisor`, no de la CLI.

**Hook sin código propio:** Claude Code filtra con `"if": "Bash(git commit*)"` y bloquea la llamada cuando el hook sale con 2, mostrando a Claude lo que el hook escribió en stderr (verificado en https://code.claude.com/docs/en/hooks). El hook queda así: `"${CLAUDE_PLUGIN_ROOT}/bin/zoem" validar 1>&2 || exit 2`. No hace falta ningún flag nuevo. *(Decisión mía)*

### 6.2 Cómo se asocia un test con su caso

En `resultados`, el nombre del testcase (o su classname) tiene que contener el ID del caso, en cualquier formato de mayúsculas y separadores: `TestTC_FUN_001_A_login`, `test_tc_fun_001_a`, `"TC-FUN-001-A: login"`. Se normaliza a `TC-FUN-001-A`. Si un caso tiene varios testcases, solo pasa si pasan todos. `failure` o `error` → `Fallido / Fail`; `skipped` → `Bloqueado`. JUnit XML es la salida común de `go test` (vía gotestsum), pytest (`--junitxml`), jest (jest-junit) y cargo-nextest.

## 7. El Excel único

**Hojas:**
1. Portada e Instrucciones: las dos portadas fusionadas. El bloque de catálogos se reescribe desde la configuración, así las listas desplegables siempre coinciden con la validación.
2. Matriz ISO 29148
3. Casos de Prueba ISO 29119
4. Registro de Defectos (Bugs)
5. **Trazabilidad** (nueva): por requisito, nº de casos, nº en Pass y en Fail, y si está cubierto
6. Dashboard Resumen
7. Dashboard QA
8. `_zoem` (oculta): por cada fila, el ID y el hash del contenido en el momento de exportar

**Exportar:** parte de la plantilla (`zoem/plantilla.xlsx` si existe, si no la que trae el binario), escribe las filas desde la 5 copiando el estilo de la fila modelo y extiende las validaciones y formatos condicionales si hay más de 96 filas. Los dashboards son fórmulas, no valores calculados. La plantilla de serie se construye a partir de los dos archivos del autor, quitando las filas de ejemplo.

**Importar (fusión a tres bandas por fila):**
- Si la fila no cambió respecto al hash de `_zoem`, se ignora.
- Si la fila cambió y el YAML no, se valida la fila y se aplica al YAML.
- Si cambiaron los dos, es un **conflicto**: se informa y no se aplica nada de esa fila.
- Fila nueva sin ID: se le asigna con la misma lógica que `nuevo`.
- Fila borrada: solo se informa; en v1 no se borran archivos.
- Las columnas de ejecución solo se aceptan en casos con `automatizada: false` (pruebas manuales) y van a `resultados.yaml` con `fuente: excel`. En los automatizados se ignoran y se avisa.
- Nunca se toca `zoem.lock`. Al final se ejecuta `validar`.

## 8. Plugin: skills, agentes y hook

```
zoem/                               # repo de este proyecto = el plugin
  .claude-plugin/plugin.json
  .claude-plugin/marketplace.json   # para instalarlo en local: claude plugin marketplace add <ruta>
  skills/{requisitos,diseno,ui,pruebas,plan,construir,revisar,desplegar}/SKILL.md
  agents/revisor.md
  agents/autor-de-tests.md
  hooks/hooks.json                  # PreToolUse: git commit → zoem validar; Edit/Write en resultados.yaml, zoem.lock, config.yaml → bloqueo (§5.2)
  bin/zoem                          # script sh que ejecuta dist/zoem-<os>-<arch>
  dist/                             # binarios compilados (no se suben a git; los genera make/go build)
  cmd/zoem/, internal/              # código Go
  flake.nix
```

**`constitucion.md` del proyecto usuario:** se crea en la primera skill y se completa en `diseno`. Incluye:
- Modo de revisión: `ligero` (por defecto: un revisor en cada punto de control), `estándar` (un revisor por lente) o `exhaustivo` (enjambre completo de lentes estilo EGM).
- Idioma del código y de la documentación.
- Lenguaje(s) y su convención de nombres oficial, con el linter que la hace cumplir.
- Formato de contrato por tipo de interfaz.
- Skill o sistema de diseño para la UI, y destino de despliegue.

**Skills** (una por fase; cada una dice al final cuál es la siguiente):

| Skill | Qué hace | Puerta de salida |
|---|---|---|
| `requisitos` | **Levantamiento con el usuario:** el agente pregunta, una cosa a la vez, hasta entender la idea completa. Qué problema resuelve y para quién. Actores. Qué hace. **Cómo funciona**: flujos paso a paso y casos de uso, incluidos los errores. **Cómo se mueven los datos**: qué entra, de dónde, dónde se guarda, a dónde sale y qué datos son sensibles. Reglas de negocio. No funcionales (rendimiento, seguridad, disponibilidad). Interfaces externas. Restricciones. Qué queda fuera. Va devolviendo lo entendido por bloques para que el usuario corrija. Todo queda en `zoem/vision.md` (problema, actores, flujos, flujo de datos y necesidades `NN-xx`). Después propone los requisitos atómicos (ISO 29148 / EARS) con `zoem nuevo req` como **versión preliminar 0.x**. Un `revisor` limpio busca ambigüedades y requisitos no singulares. **El visto bueno del usuario los pasa a `Aprobado` con versión `1.0`** | `zoem validar` + visto bueno → `estado: Aprobado`, `version: "1.0"` |
| `diseno` | **Debate de arquitectura y tecnologías con el usuario**, siempre después de requisitos aprobados. (1) Para cada decisión grande (estilo de arquitectura, lenguaje, framework, base de datos, despliegue) presenta 2 o 3 alternativas concretas con sus pros y contras frente a los requisitos y no-funcionales, pasadas por la escalera de ponytail (¿ya existe? ¿lo da la librería estándar o la plataforma?). Recomienda una y **el usuario decide**; el agente discute pero no impone. (2) Cada decisión queda como un ADR con las alternativas descartadas. (3) Con la arquitectura decidida: diseño técnico detallado y contrato de cada interfaz (pregunta el formato solo si no se deduce del stack). Convención de nombres y linter en la constitución. Revisor de lentes "zoom out/YAGNI" y "crítico" | el usuario aprueba los ADR y el diseño |
| `ui` | Solo si hay interfaz. Pregunta qué skill o sistema de diseño usar entre los instalados (p. ej. `apple-design`, `impeccable`, `frontend-design`, `minimalist-ui`), o si hay una marca. Produce `ui/DESIGN.md` con tokens y **abre en el navegador** una página de propuesta (§8.1) | el usuario elige y aprueba en la página + contraste WCAG en verde |
| `pruebas` | El agente `autor-de-tests` crea los casos (`zoem nuevo tc`) a partir de los Dado/Cuando/Entonces y escribe tests ejecutables que **fallan** (rojo). Un revisor comprueba la cobertura | `zoem validar --fase pruebas` → `zoem congelar` |
| `plan` | Tareas pequeñas en `plan/<feature>.md`, cada una ligada a un requisito o caso | aprobación |
| `construir` | Por tarea: escalera de ponytail → TDD de unidades (rojo, verde, refactor) → hacer pasar las pruebas congeladas **sin tocarlas** → documentación obligatoria → `zoem resultados` → `zoem validar` | `zoem validar --fase construir` |
| `revisar` | Un revisor limpio compara el diff con los requisitos y la constitución (nombres, documentación). Drift entre docs y código. Estado `Implementado` → `Verificado` | `zoem validar --fase revisar` |
| `desplegar` | Checklist según el destino de la constitución y smoke tests. En v1 es mínimo | smoke tests en verde |

### 8.1 La propuesta visual en el navegador

La skill `ui` genera `zoem/ui/propuesta.html`: un único archivo HTML autocontenido (sin servidor ni dependencias) que se abre con `xdg-open` en Linux u `open` en macOS. Muestra:

- **2 o 3 direcciones visuales lado a lado** para elegir.
- Por cada dirección:
  - la paleta con sus nombres de token;
  - la escala tipográfica con texto real;
  - el espaciado y los radios;
  - componentes de muestra (botón, campo, tarjeta, lista, estado vacío y error);
  - modo claro y oscuro.
- **Una insignia de contraste WCAG por cada par texto/fondo**, calculada en la propia página con JavaScript. La verificación se ve, no se promete, y no hace falta ningún comando más.

Se itera por chat: el usuario comenta, la skill regenera la página y, cuando el usuario elige, los tokens elegidos se escriben en `ui/DESIGN.md`.

**Apple como base:** si el usuario lo prefiere y la skill `apple-design` está instalada, esta guía los principios: claridad, jerarquía, movimiento con física, materiales y profundidad, y la tipografía con tamaño óptico. Ojo: las fuentes SF de Apple solo están licenciadas para plataformas Apple. En web se usa la pila `system-ui, -apple-system, …`, que muestra SF en dispositivos Apple y cae a la fuente del sistema en el resto, o una alternativa libre como Inter. *(Decisión mía)*

**Agentes:**
- `revisor`: herramientas `Read, Grep, Glob`. Recibe la lente, los artefactos y la constitución, nunca la conversación. Devuelve hallazgos Bloqueante / Mayor / Menor.
- `autor-de-tests`: lee requisitos, diseño y contratos; escribe tests. Tiene prohibido leer el código de implementación. *(Límite conocido: Claude Code no puede restringir rutas a nivel de herramienta, así que la regla va en las instrucciones y la vigila el `revisor` en la fase de pruebas.)*
- Modelo y esfuerzo: por defecto `model: inherit`. El modo de la constitución puede subir el revisor a `opus` con `effort: high`.

**Reglas de construcción** (las aplica `construir`, inspiradas en ponytail y superpowers, escritas con palabras propias):
1. ¿Hace falta? 2. ¿Ya existe en el código? 3. ¿La librería estándar? 4. ¿La plataforma? 5. ¿Una dependencia ya instalada? 6. ¿Cabe en una línea? 7. Solo entonces, el mínimo código.
- TDD por unidad.
- Un bug se corrige en la causa raíz, revisando todos los llamadores.
- Nada está terminado sin evidencia: tests ejecutados y salida vista.

## 9. Cómo se prueba Zoem

- Tests de Go en tabla por paquete. Se empieza con un solo paquete `internal/zoem` más `cmd/zoem`, y se divide solo cuando duela. *(Decisión mía)*
- **Prueba de aceptación principal:** los ejemplos de las plantillas del autor se pasan a YAML a mano (con los IDs nuevos y `automatizada` rellenado) como fixtures, y se les siembran los fallos conocidos de las plantillas. `zoem validar` tiene que detectar:
  - un caso que apunta a un requisito inexistente;
  - un método de verificación incoherente (REQ-NFR-001 dice "Análisis" y tiene caso automatizado);
  - un caso en Fail sin defecto (con `--fase revisar`).

  Los requisitos no singulares de las plantillas tienen un solo "deberá", así que **los detecta el agente `revisor`, no la CLI**. En v1 no se importan los libros antiguos. *(Decisión mía)*
- Exportar → importar sin cambios no produce cambios. Una edición simulada en los dos lados produce un conflicto.
- JUnit de ejemplo de go, pytest y jest.
- Cuando Zoem sea usable, se escriben los requisitos de Zoem con Zoem.

## 10. Lo que queda a criterio de quien construya

- La organización interna del código Go y el formato exacto de la salida de texto.
- Cómo construir la plantilla de serie fusionada (a mano en LibreOffice o con un generador en Go).
- El texto concreto de cada `SKILL.md`, respetando la tabla de §8 y que sean cortos.
- El script de compilación (Makefile o script sh) para Linux y macOS.
- El module path de Go: se propone `github.com/Davfyx07/zoem`. *(Decisión mía, basada en el usuario de git)*

---

## 11. Cambios v1.1 (aprobados por el autor el 2026-12-04; reemplazan lo anterior donde choquen)

1. **Formato `.md` con propiedades.** Cada requisito, historia, caso y defecto es un `.md` con front matter YAML (las propiedades que valida la CLI) y un cuerpo libre (notas, contexto, diagramas): `zoem/requisitos/REQ-FUN-001.md`, `zoem/historias/HU-001.md`, `zoem/pruebas/TC-FUN-001-A.md` y `zoem/defectos/BUG-001.md`. `resultados.yaml`, `config.yaml` y `zoem.lock` siguen en YAML/texto. Un archivo por elemento; las vistas generales se generan. El autor tiene dudas sobre esto: se prueba en v1.
2. **Historias de usuario (HU).** La cadena queda: Visión (NN) → Requisito (ISO 29148, "deberá") → Historia → Caso de prueba → Código. Propiedades de la HU: `id` (HU-NNN), `titulo`, `como`, `quiero`, `para` (Connextra), `requisitos` [REQ…], `estimacion`, `prioridad`, `estado` (Borrador | En revisión | Aprobada | Implementada | Verificada), `depende_de` [HU…] y `escenarios` (Gherkin: `Escenario: <nombre>` + Dado/Cuando/Entonces, con Y/Pero). INVEST se comprueba en parte con la CLI (ver tabla de la conversación: Estimable = hay estimación; Small = estimación ≤ `historias.max_estimacion` de config, por defecto 8; Testeable = ≥1 escenario y, en `construir`, cada escenario tiene un caso; Independiente = aviso si `depende_de`; Valiosa = `para` no vacío). Negociable y el resto semántico los revisa el `revisor`.
3. **Gherkin solo en la historia (opción A).** El requisito pierde la propiedad `criterios`: conserva la declaración "deberá" y el método de verificación. La columna "Criterios de Aceptación" del Excel se rellena con los escenarios de sus historias. Cada caso de prueba tiene `historia` y `escenario` (el nombre del escenario del que sale), además de `requisito` (como en la plantilla). Al congelar entra también el `.md` de la historia.
4. **Ambigüedad.** La lista de términos vagos se aplica a declaraciones, historias y escenarios, sin distinguir tildes.
5. **El Excel es solo salida.** Los artefactos se editan en `.md` (persona o agente); el Excel profesional se genera al final. Se elimina `importar` y la hoja oculta `_zoem` → la CLI queda en **6 comandos**. `exportar` tiene `--formato xlsx|md` (el `.md` es un informe consolidado). Los catálogos se ajustan en `config.yaml`; los estilos de la plantilla se generan desde el código (plantilla propia en `.xlsx`: para más adelante). Los resultados de pruebas manuales los escribe una persona en `resultados.yaml` (el hook solo bloquea al agente).
6. **Modo rápido `/zoem:dev`.** Para cosas pequeñas: 3–5 preguntas → una nota `zoem/rapido/<tema>.md` con los criterios como checklist → arquitectura y UI solo si hacen falta → TDD de unidades **obligatorio** → revisión. Sin matriz ISO, sin congelado ni Excel. Si crece, se promueve al modo completo (la checklist pasa a requisitos e historias).
7. **Skills finales (10):** `requisitos` (levantamiento + visión + requisitos), `historias`, `diseno`, `ui`, `pruebas`, `plan`, `construir`, `revisar`, `desplegar` y `dev`.
