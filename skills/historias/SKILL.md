---
name: historias
description: Deriva historias de usuario de los requisitos aprobados (fase 2 de Zoem), con formato Connextra, escenarios Gherkin con nombre y regla INVEST. Los escenarios son los criterios de aceptación de los que saldrán las pruebas.
---

# Historias de usuario (Connextra + Gherkin + INVEST)

Requisito previo: requisitos `Aprobado` (`zoem validar --fase pruebas` sin
errores de requisitos).

## 1. Proponer las historias
Agrupa los requisitos en porciones de valor para un rol. Por cada una:

```sh
zoem nuevo hu --titulo "..."
```

Completa las propiedades del `.md`:
- `como` (rol real), `quiero` (acción), `para` (beneficio para ese rol).
- `requisitos: [REQ-...]` que la historia implementa.
- `estimacion` en puntos y `prioridad` (MoSCoW).
- `escenarios`, uno o más, **con nombre**:

```gherkin
Escenario: Login con OTP válido
  DADO que tengo una cuenta activa con OTP configurado
  CUANDO envío correo, contraseña y un OTP vigente
  ENTONCES veo el panel en menos de 1,5 s
  Y el acceso queda en la bitácora
  PERO la contraseña no se guarda en claro
```

Cubre también los escenarios de error que salieron en el levantamiento.
Cada `ENTONCES` debe ser observable y medible.

## 2. INVEST
- **Independiente**: evita `depende_de`; si es inevitable, que sea explícito.
- **Negociable**: describe el qué, no el cómo.
- **Valiosa**: el `para` es un beneficio, no otra acción.
- **Estimable**: hay `estimacion`.
- **Small**: si supera `historias.max_estimacion` (8 por defecto), divídela.
- **Testeable**: cada escenario tiene Dado/Cuando/Entonces verificables.

`zoem validar` comprueba lo mecánico (Connextra, Gherkin, estimación, tamaño,
dependencias, términos vagos). Lo semántico lo revisa el `revisor`.

## 3. Revisión y aprobación
1. `zoem validar` sin errores.
2. Agente `revisor` con las lentes **invest** y **ambigüedad** sobre
   `zoem/historias/` y los requisitos que referencian.
3. El usuario decide sobre los hallazgos y aprueba: `estado: Aprobada`.

**Puerta de salida:** historias aprobadas y `zoem validar` sin errores.
**Siguiente:** skill `diseno` (o `ui` si la arquitectura ya está decidida).
