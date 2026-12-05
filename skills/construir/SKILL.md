---
name: construir
description: Implementa el plan tarea por tarea con TDD y la escalera de ponytail (fase 7 de Zoem), hasta que las pruebas congeladas pasan sin tocarlas, con la documentación obligatoria al día.
---

# Construcción (TDD + escalera de ponytail)

Requisito previo: plan aprobado y pruebas congeladas.

## Por cada tarea del plan
1. **Escalera, antes de escribir código.** Para en el primer peldaño que sirva:
   1. ¿Hace falta? (si es especulativo, no se hace: YAGNI)
   2. ¿Ya existe en este código? Búscalo y reúsalo.
   3. ¿Lo hace la librería estándar?
   4. ¿Lo da la plataforma (base de datos, navegador, SO)?
   5. ¿Lo resuelve una dependencia ya instalada?
   6. ¿Cabe en una línea?
   7. Solo entonces, el mínimo código que funciona.
2. **TDD de unidades.** Test que falla → verlo fallar → mínimo código →
   verlo pasar → refactor con los tests en verde.
3. **Pruebas de aceptación congeladas:** hazlas pasar **sin modificarlas**.
   Si crees que una está mal, para y díselo al usuario; no la toques.
4. **Documentación obligatoria** en la misma tarea: comentario de documentación
   en todo símbolo público (godoc, rustdoc, TSDoc, docstring), README del
   módulo si cambia su uso y contrato (OpenAPI…) si cambia la interfaz.
5. Nombres según la convención de la constitución; el linter en verde.
6. Marca la tarea `[x]` en el plan y haz commit.

## Bugs
Primero un test que reproduzca el bug. Arregla la **causa raíz**: revisa a
todos los que llaman a la función, no solo al caso reportado. Si un test
congelado falla, crea el defecto con `zoem nuevo bug --caso TC-...`.

## Al terminar la funcionalidad
```sh
zoem resultados
zoem validar --fase construir --req <REQ,...>
```
Nada se da por terminado sin evidencia: tests ejecutados y salida leída.
Marca los requisitos `estado: Implementado` y las historias `Implementada`.

**Puerta de salida:** todas las pruebas automatizadas en Pass según `zoem resultados`.
**Siguiente:** skill `revisar`.
