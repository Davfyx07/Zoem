# Zoem

> Llevar un proyecto de la idea al código verificado, con requisitos trazables a tests.

Zoem es un **plugin de Claude Code** junto con una **CLI pequeña en Go** (`zoem`).

- El plugin guía con skills todo el ciclo de vida del software: levantamiento de la idea, requisitos, historias de usuario, arquitectura, UI, pruebas, plan, construcción, revisión y despliegue.
- La CLI hace lo que **no debe decidir un modelo**: asignar IDs, validar, mantener la trazabilidad, congelar las pruebas, registrar resultados reales y generar el Excel.

```
Visión (NN-xx) → Requisito (ISO 29148) → Historia de usuario → Caso de prueba (ISO 29119-3) → Código (TDD)
```

Cada paso queda en un `.md` dentro de tu repo. Lo editan igual tú y el agente. Al final, Zoem genera un **Excel profesional** y un **informe `.md`**.

---

## Índice

1. [Por qué Zoem](#por-qué-zoem)
2. [Instalación](#instalación)
3. [Inicio rápido](#inicio-rápido)
4. [Las skills (el flujo)](#las-skills-el-flujo)
5. [La CLI](#la-cli)
6. [Un recorrido real](#un-recorrido-real)
7. [Archivos y formato](#archivos-y-formato)
8. [Reglas de calidad](#reglas-de-calidad)
9. [Excel e informe](#excel-e-informe)
10. [Desarrollo de Zoem](#desarrollo-de-zoem)
11. [Limitaciones y hoja de ruta](#limitaciones-y-hoja-de-ruta)

---

## Por qué Zoem

Los agentes de código fallan de formas previsibles:
- empiezan a programar antes de entender qué se pide;
- validan sus propias suposiciones;
- "arreglan" el test en vez del código;
- dejan documentación que contradice el código.

Zoem responde a cada fallo con una pieza concreta:

| Problema | Qué hace Zoem |
|---|---|
| Se programa sin entender | El levantamiento hace preguntas de una en una y deja `vision.md` antes de escribir requisitos |
| Requisitos ambiguos | Sintaxis ISO 29148 ("deberá"), detector de términos vagos y un revisor con contexto limpio |
| Historias mal escritas | Connextra (Como/Quiero/Para), escenarios Gherkin e INVEST, comprobados por la CLI y por el revisor |
| El agente se revisa a sí mismo | Agente `revisor` sin la conversación (idea del Elephant-Goldfish Model de Google) |
| Tests adaptados al código | Los tests los escribe un agente que **no ve la implementación** y se **congelan con hash** antes de programar |
| "Ya pasa", sin evidencia | `zoem resultados` **ejecuta** los tests y solo acepta el JUnit de esa misma ejecución |
| Documentación que se pudre | Revisión de drift y documentación obligatoria en cada tarea |
| Sobreingeniería | Escalera de ponytail antes de escribir código: ¿hace falta? ¿ya existe? ¿lo da la librería estándar? |

---

## Instalación

### Requisitos
- [Claude Code](https://code.claude.com).
- Go 1.26 o superior para compilar la CLI (con Nix: `nix develop` ya lo trae).

### 1. Compilar la CLI
```sh
git clone https://github.com/Davfyx07/Zoem.git zoem && cd zoem
nix develop          # opcional: entorno con Go
make dist            # binarios en dist/ para linux y macOS (amd64, arm64)
bin/zoem --help      # comprobar
```
Sin Nix ni Make: `go build -o dist/zoem-$(go env GOOS)-$(go env GOARCH) ./cmd/zoem`.

### 2. Instalar el plugin en Claude Code
```sh
claude plugin marketplace add /ruta/a/zoem
claude plugin install zoem@zoem
```
Abre una sesión nueva de Claude Code en tu proyecto. Mientras el plugin está activo, el comando `zoem` está en el PATH de Claude, porque Claude Code añade la carpeta `bin/` del plugin.

Para comprobar el plugin: `claude plugin validate /ruta/a/zoem`.

---

## Inicio rápido

**Proyecto o funcionalidad nueva (modo completo):**
```
/zoem:requisitos   →  /zoem:historias  →  /zoem:diseno  →  /zoem:ui (si hay interfaz)
→  /zoem:pruebas   →  /zoem:plan       →  /zoem:construir  →  /zoem:revisar  →  /zoem:desplegar
```

**Cambio pequeño (modo rápido):**
```
/zoem:dev
```

Cada skill termina diciendo cuál es la siguiente y qué tiene que estar en verde para avanzar.

---

## Las skills (el flujo)

| Skill | Para qué sirve | Produce | Puerta de salida |
|---|---|---|---|
| `requisitos` | Entrevista una pregunta a la vez (problema, actores, flujos, **flujo de datos**, reglas, no funcionales) y formaliza requisitos ISO 29148 sin ambigüedad. Nacen como **0.x**; el visto bueno del usuario los deja en **1.0** | `zoem/vision.md`, `zoem/constitucion.md`, `zoem/requisitos/*.md` | `zoem validar` y aprobación |
| `historias` | Deriva historias de usuario: Connextra, escenarios Gherkin con nombre, INVEST | `zoem/historias/*.md` | `zoem validar` y aprobación |
| `diseno` | **Debate contigo** la arquitectura y las tecnologías: 2–3 alternativas por decisión, recomendación y decides tú. ADRs, diseño técnico, contratos (OpenAPI, AsyncAPI, GraphQL, proto), convención de nombres y linter | `zoem/decisiones/`, `zoem/diseno/` | aprobación |
| `ui` | Solo si hay interfaz. Pregunta qué skill de diseño usar (p. ej. `apple-design`) y abre en el **navegador** 2–3 propuestas con paleta, tipografía, componentes, claro/oscuro e insignias de contraste WCAG | `zoem/ui/propuesta.html`, `zoem/ui/DESIGN.md` | elección y contraste AA |
| `pruebas` | El agente `autor-de-tests` escribe un caso y un test por escenario, **sin ver el código**, en rojo. Después se congelan | `zoem/pruebas/*.md`, tests, `zoem/zoem.lock` | `zoem validar --fase construir` |
| `plan` | Tareas pequeñas, cada una con su historia, escenario, caso y comando de verificación | `zoem/plan/*.md` | aprobación |
| `construir` | Escalera de ponytail, TDD, pruebas congeladas en verde sin tocarlas y documentación obligatoria | código | `zoem resultados` todo en Pass |
| `revisar` | Revisor limpio del diff, drift entre docs y código, verificación y Excel/informe | `zoem/zoem.xlsx`, `zoem/informe.md` | `zoem validar --fase revisar` |
| `desplegar` | Checklist según el destino, smoke tests y nota de versión | `zoem/versiones/*.md` | smoke tests en verde |
| `dev` | Modo rápido: 3–5 preguntas, checklist de criterios, TDD obligatorio y revisión. Sin ISO, sin congelado ni Excel. Se promueve al modo completo si crece | `zoem/rapido/*.md` | checklist y tests en verde |

**Agentes del plugin:**
- `revisor`: solo lectura y contexto limpio. Lentes: ambigüedad, INVEST, zoom-out/YAGNI, crítico, comprensión, cobertura y diff.
- `autor-de-tests`: escribe pruebas desde la especificación, nunca desde el código.

**Hooks del plugin:**
- Antes de cada `git commit` del agente se ejecuta `zoem validar`; si hay errores, el commit se bloquea.
- El agente no puede editar a mano `zoem/resultados.yaml`, `zoem/zoem.lock` ni `zoem/config.yaml`. Solo los escriben la CLI o una persona.

---

## La CLI

| Comando | Qué hace |
|---|---|
| `zoem nuevo req --tipo FUN\|NFR\|INT --titulo T` | Crea el siguiente `REQ-<TIPO>-NNN.md` (Borrador, versión 0.1) |
| `zoem nuevo hu --titulo T` | Crea la siguiente `HU-NNN.md` (Borrador) |
| `zoem nuevo tc --req R --titulo T` | Crea el siguiente caso del requisito: `TC-FUN-001-A`, `-B`… |
| `zoem nuevo bug --caso TC --resumen S` | Crea el siguiente `BUG-NNN.md` (Abierto) |
| `zoem validar [--fase pruebas\|construir\|revisar] [--req R1,R2]` | Comprueba integridad, trazabilidad, INVEST y pruebas congeladas; con `--fase`, también las condiciones para pasar de fase |
| `zoem estado [--req R1,R2]` | Tabla por requisito: estado, historias, casos, congelados, pass/fail y **siguiente paso** |
| `zoem congelar [--req R1,R2]` | Guarda en `zoem.lock` el sha256 de requisitos, historias, casos y archivos de test aprobados |
| `zoem resultados` | **Ejecuta** el comando de tests de `config.yaml`, lee el JUnit nuevo y actualiza `resultados.yaml` |
| `zoem exportar [--formato xlsx\|md] [-o ruta]` | Genera `zoem/zoem.xlsx` (por defecto) o `zoem/informe.md` |
| `zoem ayuda` (`-h`, `--help`) | Muestra la ayuda |

**Códigos de salida:**
- `0`: todo bien.
- `1`: errores de validación, precondiciones no cumplidas o archivos ilegibles.
- `2`: error de uso o de lectura/escritura.

`zoem` busca la raíz del proyecto subiendo desde la carpeta actual. Se detiene en la primera que tenga un `zoem/` con contenido de Zoem o un `.git`, así que funciona desde cualquier subcarpeta.

---

## Un recorrido real

Las salidas son reales, copiadas de una ejecución. Entre comando y comando se editan los `.md` (eso lo hacen el agente o tú). Abajo se indica qué se editó en cada paso.

**1. Requisito e historia.** Tras `nuevo req` se completan las propiedades del requisito (`declaracion` con "deberá", `prioridad`, `verificacion`) y, con el visto bueno, queda `estado: Aprobado` y `version: "1.0"`. Tras `nuevo hu` se completan `como`, `quiero`, `para`, `requisitos`, un escenario y `estado: Aprobada`, pero **se olvida la estimación**:
```
$ zoem nuevo req --tipo FUN --titulo "Inicio de sesión con OTP"
creado: zoem/requisitos/REQ-FUN-001.md
$ zoem nuevo hu --titulo "Iniciar sesión"
creado: zoem/historias/HU-001.md
$ zoem validar
error: HU-001: INVEST-Estimable: falta estimación
aviso: REQ-FUN-001: verificación 'Prueba' sin casos
resultado: 1 errores, 1 avisos
```

**2. Caso de prueba (antes del código).** Se añade `estimacion: 3` a la historia. Tras `nuevo tc` se completan `historia`, `escenario`, `nivel`, `tipo`, `prioridad`, `esperado`, `automatizada: true` y `archivo`, y se escriben el test (en rojo) y el `pruebas.comando` de `config.yaml`. Zoem exige congelar antes de construir:
```
$ zoem nuevo tc --req REQ-FUN-001 --titulo "Login con OTP válido"
creado: zoem/pruebas/TC-FUN-001-A.md
$ zoem validar --fase construir
aviso: TC-FUN-001-A: sin resultado
error: TC-FUN-001-A: TC-FUN-001-A no está congelado
resultado: 1 errores, 1 avisos
$ zoem congelar --req REQ-FUN-001
nuevo: tests/tc_fun_001_a_test.sh
nuevo: zoem/historias/HU-001.md
nuevo: zoem/pruebas/TC-FUN-001-A.md
nuevo: zoem/requisitos/REQ-FUN-001.md
```

**3. Los tests, en rojo antes de implementar:**
```
$ zoem resultados
TC-FUN-001-A: Fallido / Fail
resultado: 0 pass, 1 fail, 0 bloqueados
$ zoem estado
REQ          ESTADO    HU  CASOS  CONGELADOS  PASS/FAIL  SIGUIENTE
REQ-FUN-001  Aprobado  1   1      1           0/1        construir
resumen: 1 requisitos, 0 verificados
```

**4. La trampa que Zoem detecta.** El agente "arregla" el test en vez del código:
```
$ zoem validar
error: TC-FUN-001-A: prueba congelada modificada: tests/tc_fun_001_a_test.sh
resultado: 1 errores, 0 avisos
```

**5. Se deshace el cambio del test, se implementa el código de verdad, se verifica y se exporta.** Pasar el requisito a `Implementado` o `Verificado` **no** rompe el congelado, porque se congela el contrato, no el estado:
```
$ zoem resultados
TC-FUN-001-A: Aprobado / Pass
resultado: 1 pass, 0 fail, 0 bloqueados
$ zoem validar --fase revisar --req REQ-FUN-001
resultado: 0 errores, 0 avisos
$ zoem exportar
exportado: zoem/zoem.xlsx
$ zoem exportar --formato md
exportado: zoem/informe.md
```

---

## Archivos y formato

```
zoem/
  constitucion.md        # estándares del proyecto: modo de revisión, idiomas, nombres, linter, contratos, UI, despliegue
  vision.md              # resultado del levantamiento: problema, actores, flujos, datos, NN-xx
  requisitos/REQ-FUN-001.md
  historias/HU-001.md
  pruebas/TC-FUN-001-A.md
  defectos/BUG-001.md
  decisiones/ADR-001-<tema>.md
  diseno/<funcionalidad>.md  y  diseno/contratos/
  ui/propuesta.html  y  ui/DESIGN.md
  plan/<funcionalidad>.md
  rapido/<tema>.md       # modo rápido
  config.yaml            # comando de tests y catálogos propios
  resultados.yaml        # solo lo escriben `zoem resultados` o una persona
  zoem.lock              # solo lo escribe `zoem congelar`: hash del contrato de cada artefacto y de cada test
  zoem.xlsx, informe.md  # generados por `zoem exportar`
```

Cada requisito, historia, caso y defecto es un `.md` con **propiedades** arriba (front matter YAML) y **texto libre** abajo. La CLI valida solo las propiedades. En Obsidian se ven como notas con propiedades.

### Requisito
```markdown
---
id: REQ-FUN-001
tipo: Funcional                 # Funcional | No Funcional | Interfaz
titulo: Inicio de sesión con OTP
version: "1.0"                  # 0.x = preliminar; 1.0 = visto bueno del usuario
fecha: "2026-12-04"
estado: Aprobado                # Borrador | En revisión | Aprobado | Implementado | Verificado
necesidad: "NN-01: solo personal autorizado accede al sistema"
declaracion: Cuando un usuario registrado envíe credenciales válidas y un OTP vigente, el Sistema deberá abrir su sesión en menos de 1,5 segundos.
prioridad: Must Have            # Must Have | Should Have | Could Have | Won't Have
verificacion: Prueba            # Prueba | Inspección | Análisis | Demostración
origen: [NN-01]
---

## Notas
Acordado con el usuario el 2026-12-04.
```
Otras propiedades: `fuente`, `actores`, `precondiciones`, `postcondiciones`, `riesgo`, `estabilidad`, `esfuerzo`, `depende_de`, `calidad` (ISO 25010) y `observaciones`. Los criterios Gherkin **no** van aquí: viven en las historias, y el Excel los copia en la columna "Criterios de Aceptación".

### Historia de usuario
```markdown
---
id: HU-001
titulo: Iniciar sesión
como: usuario registrado
quiero: entrar con mi correo, contraseña y un código OTP
para: ver mis pedidos sin que otra persona pueda hacerlo
requisitos: [REQ-FUN-001]
estimacion: 3
prioridad: Must Have
estado: Aprobada                # Borrador | En revisión | Aprobada | Implementada | Verificada
escenarios: |
  Escenario: Login con OTP válido
    DADO que tengo una cuenta activa con OTP configurado
    CUANDO envío correo, contraseña y un OTP vigente
    ENTONCES veo el panel en menos de 1,5 s
    Y el acceso queda en la bitácora
---
```

### Caso de prueba
```markdown
---
id: TC-FUN-001-A
requisito: REQ-FUN-001
historia: HU-001
escenario: Login con OTP válido   # el nombre exacto del escenario de la historia
titulo: Login con OTP válido
nivel: Sistema                     # Unitaria | Integración | Sistema | Aceptación
tipo: Funcional                    # Funcional | Seguridad | Rendimiento | Usabilidad | Regresión
prioridad: Alta                    # Alta | Media | Baja
esperado: Panel visible en menos de 1,5 s
automatizada: true
archivo: tests/login_test.go       # un archivo de test por caso
---
```
El test automatizado lleva el ID del caso en su nombre, en cualquier formato: `TestTC_FUN_001_A_login`, `test_tc_fun_001_a` o `"TC-FUN-001-A: login"`.

### Defecto
```markdown
---
id: BUG-001
caso: TC-FUN-001-A
resumen: El OTP caducado se acepta
severidad: Alta                    # Crítica | Alta | Media | Baja
prioridad: Alta
estado: Abierto                    # Abierto | En Corrección | Listo para Retest | Cerrado
responsable: ...
---
```

### config.yaml
```yaml
pruebas:
  comando: "gotestsum --junitfile zoem/.junit.xml ./..."   # o pytest --junitxml=zoem/.junit.xml, jest-junit, nextest…
  junit: zoem/.junit.xml
historias:
  max_estimacion: 8          # INVEST-Small
catalogos:                   # opcional: sustituye un catálogo completo
  riesgo: [Crítico, Alto, Medio, Bajo]
```

---

## Reglas de calidad

**Integridad.** Se comprueba siempre, y el hook de commit la exige:
- IDs con el formato correcto e iguales al nombre del archivo, sin duplicados.
- Valores dentro de su catálogo.
- Las referencias entre requisitos, historias, casos y defectos existen.
- Desde "En revisión", el requisito usa "deberá".
- La versión es 0.x en Borrador y ≥ 1.0 cuando el requisito está aprobado.
- Connextra, Gherkin e INVEST en las historias (Estimable y Testeable son errores; Small e Independiente, avisos).
- El escenario de cada caso existe en su historia, y esa historia cubre su requisito.
- Hashes de las pruebas congeladas.
- Un Pass automatizado tiene que venir de JUnit.

**Por fase (`--fase`):**
- `pruebas`: los requisitos y las historias del alcance están aprobados.
- `construir`: cada escenario tiene su caso, y los casos están completos y congelados.
- `revisar`: todo en Pass, ningún Fail sin defecto y ningún defecto Crítico o Alto abierto.

**Ambigüedad.** Avisa de términos vagos como rápido, fácil, intuitivo, robusto, eficiente, amigable, y/o, etc. o entre otros. No distingue tildes y se aplica a declaraciones, historias y escenarios. Lo que una lista no ve lo revisa el agente `revisor`.

**Protección contra trampas.** Pensada para un agente descuidado, no malicioso:
- Las pruebas congeladas tienen hash. En los `.md` se congela el **contrato**: las propiedades, sin el `estado` (que avanza a Implementado o Verificado) ni las notas del cuerpo. Los archivos de test se congelan enteros.
- `resultados` ejecuta los tests él mismo y rechaza un JUnit anterior a la ejecución.
- Un Pass antiguo se pierde si el test ya no se ejecuta.
- Los hooks impiden que el agente edite `resultados.yaml`, `zoem.lock` y `config.yaml`.
- Volver a congelar requiere tu aprobación.

---

## Excel e informe

`zoem exportar` genera un libro con estas hojas:

| Hoja | Contenido |
|---|---|
| Portada e Instrucciones | Control documental, reglas de redacción y catálogos |
| Matriz ISO 29148 | Las 20 columnas de la plantilla de requisitos; los criterios se calculan desde las historias |
| Historias de Usuario | Connextra, escenarios, estimación, estado y casos |
| Casos de Prueba ISO 29119 | Las 17 columnas de la plantilla, más "Historia y Escenario"; colores verde, rojo y amarillo según el estado de ejecución |
| Registro de Defectos (Bugs) | Las 8 columnas de la plantilla |
| Trazabilidad | Requisito → historias → casos, pass/fail y "Cubierto" |
| Dashboard | Indicadores con fórmulas COUNTIF/COUNTIFS que se recalculan al abrir |

Todas las tablas tienen cabeceras con estilo, paneles inmovilizados y autofiltro. El Excel es **solo salida**: los cambios se hacen en los `.md` y se vuelve a exportar.

`zoem exportar --formato md` genera `zoem/informe.md`: un resumen y las mismas tablas en Markdown, más rápido de leer en el repo o en Obsidian.

---

## Desarrollo de Zoem

```sh
nix develop
make test        # go test -race ./...
make dist        # binarios
claude plugin validate .
```

| Ruta | Contenido |
|---|---|
| `cmd/zoem/` | La CLI: un archivo por comando |
| `internal/zoem/` | Modelo, carga de `.md`, IDs, validación, lock, JUnit, informe y Excel |
| `tests/` | Pruebas de los archivos del plugin (manifiestos, hooks, agentes y skills) |
| `skills/`, `agents/`, `hooks/`, `.claude-plugin/`, `bin/` | El plugin de Claude Code |
| `docs/superpowers/specs/` | Documento de diseño (la §11 recoge la v1.1) |
| `docs/superpowers/plans/` | Planes de implementación |

Convenciones:
- Identificadores de Go en inglés; mensajes, comandos y propiedades en español.
- Cada función pública lleva su comentario de documentación.
- TDD: cada cambio llega con un test que primero falló.

---

## Limitaciones y hoja de ruta

- **Windows** no está soportado todavía (solo Linux y macOS).
- **El binario no viene compilado:** hay que ejecutar `make dist` en el plugin. Publicar en el marketplace exigirá binarios por release. Además, claude.ai/Cowork no aceptan plugins con `bin/`.
- **Protección contra trampas local:** un agente decidido podría saltársela desde Bash. La versión hermética es ejecutar los tests en CI.
- **Excel:** los estilos los genera el código. Una plantilla `.xlsx` propia queda para una versión posterior.
- **Menores conocidos:**
  - los IDs borrados se reutilizan;
  - las rutas absolutas en `archivo` dan errores poco claros;
  - los errores de YAML pueden ocupar varias líneas;
  - `zoem <cmd> -h` sale con código 2.
- **Por probar en uso real:** un `.md` por elemento frente a un documento general.

---

Licencia: [MIT](LICENSE).
