---
name: pruebas
description: Escribe los casos de prueba y los tests de aceptación a partir de los escenarios de las historias aprobadas, antes del código (fase 5 de Zoem), y los congela con hash para que nadie los cambie al implementar.
---

# Pruebas de aceptación (antes del código)

Requisito previo: historias `Aprobada` (`zoem validar --fase pruebas --req ...`).

## 1. Configurar el runner
Si `zoem/config.yaml` no tiene `pruebas.comando`, propón su contenido según el
stack y **pide al usuario que lo guarde él**: el plugin te impide escribir ese
archivo (ni con Edit/Write ni por Bash), porque elegir cómo se ejecutan los
tests no puede depender del agente. Tiene que generar **JUnit XML** en
`pruebas.junit`:

| Stack | comando |
|---|---|
| Go | `gotestsum --junitfile zoem/.junit.xml ./...` |
| Python | `pytest --junitxml=zoem/.junit.xml` |
| JS/TS | `jest --reporters=default --reporters=jest-junit` (con `JEST_JUNIT_OUTPUT_FILE=zoem/.junit.xml`) |
| Rust | `cargo nextest run --profile ci` (junit en la config de nextest) |

```yaml
pruebas:
  comando: "..."
  junit: zoem/.junit.xml
```

## 2. Escribir los tests sin ver el código
Por cada historia aprobada de la funcionalidad, lanza el agente
`autor-de-tests` con la ruta de la historia, sus requisitos, el diseño y los
contratos. **No le pases el código ni la conversación.** Crea un caso por
escenario (`zoem nuevo tc`), un archivo de test por caso y deja los tests en
rojo.

## 3. Revisar la cobertura
1. `zoem validar --fase construir --req <REQ,...>` debe quejarse solo de
   "no está congelado" (todo escenario tiene caso y todo caso está completo).
2. Agente `revisor` con la lente **cobertura**.
3. Enseña al usuario los casos (ID → escenario → archivo) y pide su visto
   bueno.

## 4. Congelar
```sh
zoem congelar --req REQ-FUN-001,REQ-FUN-002
```
Desde aquí, cambiar un test, un caso, una historia o un requisito congelado
hace fallar `zoem validar` (y el hook bloquea el commit).

**Volver a congelar exige la aprobación explícita del usuario en el chat**,
enseñándole antes qué cambió (`zoem congelar` lo lista y queda en el diff de
`zoem/zoem.lock`). Nunca re-congeles para que un test "pase".

**Puerta de salida:** casos congelados y `zoem validar --fase construir` sin errores.
**Siguiente:** skill `plan`.
