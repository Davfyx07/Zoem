---
name: diseno
description: Debate con el usuario la arquitectura y las tecnologías después de tener requisitos e historias aprobados (fase 3 de Zoem), registra cada decisión como ADR y produce el diseño técnico y los contratos de interfaz.
---

# Diseño: arquitectura y tecnologías (debate con el usuario)

El usuario decide; tú discutes con argumentos, no impones. Nunca pases al
código desde aquí.

## 1. Decisiones grandes, una a una
Para cada decisión que los requisitos obliguen a tomar (estilo de
arquitectura, lenguaje, framework, base de datos, autenticación, despliegue):
1. Escalera antes de proponer: ¿hace falta? ¿ya existe en el proyecto? ¿lo
   resuelve la librería estándar o la plataforma? ¿una dependencia ya
   instalada?
2. Presenta **2–3 alternativas concretas** con pros y contras medidos contra
   los requisitos no funcionales (rendimiento, seguridad, coste, equipo).
3. Recomienda una y di por qué. Pregunta. **Decide el usuario.**
4. Escribe un ADR en `zoem/decisiones/ADR-NNN-<tema>.md`: contexto,
   alternativas, decisión, consecuencias, requisitos afectados.

## 2. Diseño técnico
`zoem/diseno/<funcionalidad>.md` con front matter
`requisitos: [REQ-...]` y: componentes y responsabilidades, flujo de datos
(Mermaid), modelo de datos, manejo de errores y seguridad.

## 3. Contratos de interfaz (antes del código)
En `zoem/diseno/contratos/`, según el tipo de interfaz:
REST → OpenAPI 3.1 · eventos/websockets → AsyncAPI · GraphQL → SDL ·
RPC → `.proto`. Pregunta el formato **solo** si no se deduce del stack.

## 4. Constitución
Completa `zoem/constitucion.md` con: lenguajes y su convención de nombres
oficial (Go: MixedCaps · Rust: snake_case/UpperCamel · Python: PEP 8 ·
TS: camelCase/PascalCase · C++: el estilo elegido), el linter que la hace
cumplir (golangci-lint, clippy, ruff, eslint, clang-tidy) y configurado en
el repo, el formato de contrato y el destino de despliegue.

## 5. Revisión
Agente `revisor` con las lentes **zoom-out** y **crítico** sobre los ADR,
el diseño y los contratos. El usuario decide sobre los hallazgos y aprueba.

**Puerta de salida:** ADRs y diseño aprobados por el usuario.
**Siguiente:** skill `ui` si hay interfaz; si no, `pruebas`.
