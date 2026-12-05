---
name: requisitos
description: Levanta y formaliza los requisitos de una idea con el usuario (fase 1 de Zoem). Entrevista una pregunta a la vez, escribe zoem/vision.md y los requisitos ISO 29148 en zoem/requisitos/*.md, sin ambigüedades. Úsala al empezar un proyecto o una funcionalidad nueva.
---

# Requisitos (levantamiento + ISO 29148)

Objetivo: entender la idea **antes** de escribir nada, y dejar requisitos
verificables, singulares y trazables. El usuario es el dueño; tú preguntas,
propones y escribes.

## 0. Preparación
- Si no existe `zoem/constitucion.md`, créalo preguntando solo esto: modo de
  revisión (`ligero` por defecto: un revisor por puerta; `estándar`: un revisor
  por lente; `exhaustivo`: todas las lentes) e idioma del código y de la
  documentación (recomendado: código en inglés, documentación en español).

## 1. Levantamiento (una pregunta por mensaje)
Recorre este territorio, sin leerlo como cuestionario; cada pregunta se apoya
en la respuesta anterior:
- Qué problema resuelve y para quién. Qué pasa hoy sin esto.
- Actores (personas y sistemas).
- Qué hace: funcionalidades, en palabras del usuario.
- **Cómo funciona**: flujos paso a paso, incluidos los errores y casos raros.
- **Cómo se mueven los datos**: qué entra, de dónde, dónde se guarda, a dónde
  sale, quién lo ve, qué es sensible (datos personales, pagos, credenciales).
- Reglas de negocio. No funcionales con números (tiempos, volumen,
  disponibilidad, seguridad). Interfaces externas. Restricciones.
- Qué queda fuera (no-objetivos).

Cada 3–4 respuestas, **devuelve lo entendido** en un bloque corto y pregunta
qué falta o está mal. Nunca inventes una respuesta: si el usuario no sabe,
anótalo como pregunta abierta.

## 2. Visión
Escribe `zoem/vision.md`: problema, actores, flujos (puedes usar diagramas
Mermaid), flujo de datos, no funcionales, fuera de alcance y la lista de
necesidades `NN-01`, `NN-02`… Enséñasela al usuario y ajusta.

## 3. Requisitos
Por cada necesidad, crea requisitos atómicos:

```sh
zoem nuevo req --tipo FUN|NFR|INT --titulo "..."
```

Completa las propiedades del `.md` (el cuerpo es libre para notas):
- `declaracion`: `[Condición] + [Sujeto] + deberá + [Acción] + [Restricción medible]`.
  Un solo "deberá". Nada de rápido, fácil, intuitivo, robusto, y/o, etc.
- `necesidad`, `origen: [NN-xx]`, `prioridad` (MoSCoW), `riesgo`,
  `estabilidad`, `verificacion`, `actores`, `precondiciones`, `postcondiciones`.
- `version: "0.x"` y `estado: Borrador` mientras se discute; `En revisión`
  cuando esté completo.

Los criterios Gherkin **no** van aquí: van en las historias (skill `historias`).

## 4. Revisión y aprobación
1. `zoem validar` y corrige todos los errores y avisos de ambigüedad.
2. Lanza el agente `revisor` con la lente **ambigüedad** sobre
   `zoem/vision.md` y `zoem/requisitos/` (sin pasarle la conversación).
3. Presenta los hallazgos al usuario; él decide qué se cambia.
4. **Solo con su visto bueno explícito**: `estado: Aprobado` y `version: "1.0"`
   (los cambios aprobados más tarde suben a 1.1, 1.2…).

**Puerta de salida:** `zoem validar` sin errores y requisitos aprobados.
**Siguiente:** skill `historias`.
