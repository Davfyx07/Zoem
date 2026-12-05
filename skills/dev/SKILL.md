---
name: dev
description: Modo rápido de Zoem para cambios pequeños que no necesitan requisitos ISO ni historias formales. Pocas preguntas, criterios en una checklist, diseño y UI solo si hacen falta, TDD obligatorio y revisión del diff.
---

# Modo rápido (/zoem:dev)

Para cambios pequeños: un ajuste, una herramienta interna, un prototipo que
se va a quedar. Si al preguntar resulta ser grande (varios actores, datos
sensibles, más de un día de trabajo), propón pasar al modo completo
(`requisitos`).

## 1. Entender (3–5 preguntas, una a la vez)
- ¿Qué es y para quién?
- ¿Cuándo está terminado? (lo que el usuario verá funcionar)
- ¿Qué no debe romperse?
- Solo si aplica: datos que toca y si hay interfaz.

## 2. Nota rápida
`zoem/rapido/<tema>.md`:
```markdown
# <tema>
Qué y para quién: …
## Criterios (checklist)
- [ ] DADO … CUANDO … ENTONCES …
- [ ] …
## Fuera de alcance
- …
```
Los criterios siguen siendo verificables y sin ambigüedad. Pide el visto bueno.

## 3. Diseño y UI solo si hacen falta
Si hay que elegir tecnología, una mini-decisión con 2 alternativas y la
recomendación; decide el usuario. Si hay interfaz nueva, usa la skill `ui`
en versión corta (una sola dirección).

## 4. Construir con TDD (obligatorio)
Escalera de ponytail antes de cada cambio (¿hace falta?, ¿ya existe?,
¿librería estándar?, ¿plataforma?, ¿dependencia instalada?, ¿una línea?).
Cada criterio de la checklist tiene al menos un test que se vio fallar antes
de pasar. Documentación de lo público.

## 5. Revisar
Agente `revisor` con la lente **diff** contra la nota rápida. Corrige lo
Bloqueante y Mayor con un test. Marca la checklist.

Sin matriz ISO, sin congelado y sin Excel. Si el cambio crece, **promuévelo**:
convierte cada criterio en un requisito (`zoem nuevo req`) y una historia, y
sigue el modo completo desde `historias`.
