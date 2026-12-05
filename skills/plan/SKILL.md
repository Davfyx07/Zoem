---
name: plan
description: Divide una funcionalidad con pruebas congeladas en tareas pequeñas y verificables (fase 6 de Zoem), cada una ligada a su historia, escenario y caso de prueba.
---

# Plan de implementación

Requisito previo: pruebas congeladas (`zoem validar --fase construir --req ...`).

Escribe `zoem/plan/<funcionalidad>.md`:

```markdown
---
requisitos: [REQ-FUN-001, REQ-FUN-002]
historias: [HU-001]
---
# Plan: <funcionalidad>

## Archivos
- `ruta/archivo.go`: responsabilidad en una línea.

## Tareas
- [ ] T1 — <qué> · HU-001 / "Login con OTP válido" / TC-FUN-001-A
      Archivos: … · Verificación: `go test ./auth -run TestTC_FUN_001_A`
- [ ] T2 — …
```

Reglas:
- Cada tarea cabe en un ciclo TDD y deja algo comprobable.
- Cada tarea nombra la historia, el escenario y el caso que hace pasar, y el
  **comando exacto** que lo verifica.
- Firmas, nombres y valores concretos que el implementador no puede deducir;
  nada de "manejar casos borde" o "añadir validación apropiada".
- Orden por dependencias; las tareas independientes se marcan como tales.
- Respeta la constitución (nombres, documentación, contratos).

Enseña el plan al usuario y pide su aprobación.

**Puerta de salida:** plan aprobado.
**Siguiente:** skill `construir`.
