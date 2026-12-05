---
name: desplegar
description: Prepara y ejecuta el despliegue de una funcionalidad verificada según el destino de la constitución, con checklist, smoke tests y nota de versión (fase 9 de Zoem, opcional).
---

# Despliegue

Requisito previo: `zoem validar --fase revisar` sin errores.

1. Lee el destino en `zoem/constitucion.md` (si no está, pregúntalo y
   guárdalo).
2. **Checklist** adaptado al destino, revisado con el usuario:
   - build reproducible y versión etiquetada;
   - variables de entorno y secretos fuera del repo;
   - migraciones de datos con vuelta atrás;
   - observabilidad mínima (logs de errores y salud);
   - plan de rollback.
3. **Antes de cualquier acción irreversible o pública** (push a producción,
   publicar un paquete, migrar datos reales) pide confirmación explícita.
4. Despliega y ejecuta **smoke tests** contra el entorno: los escenarios
   críticos (Must Have) de las historias.
5. Escribe la **nota de versión** en `zoem/versiones/<versión>.md`:
   requisitos e historias incluidos, defectos conocidos y cómo volver atrás.

**Puerta de salida:** smoke tests en verde y nota de versión escrita.
