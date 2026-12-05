---
name: revisar
description: Revisa con un agente de contexto limpio el diff de una funcionalidad contra sus requisitos, historias y constitución, comprueba el drift entre documentación y código, verifica y exporta el Excel y el informe (fase 8 de Zoem).
---

# Revisión y verificación

Requisito previo: `zoem resultados` con todo en Pass.

1. **Revisión independiente.** Lanza el agente `revisor` con la lente
   **diff**, pasándole: el rango de commits, los requisitos e historias del
   alcance, `zoem/constitucion.md`, el diseño y los contratos. Nunca la
   conversación.
2. **Drift.** Comprueba que el README, los contratos y el diseño describen lo
   que hace el código ahora; corrige el que esté mal (pregunta al usuario si
   no está claro cuál es la verdad).
3. Presenta los hallazgos al usuario ordenados por gravedad. Corrige los
   Bloqueantes y Mayores con TDD (test que falla → arreglo → suite verde);
   los Menores, al usuario.
4. ```sh
   zoem resultados
   zoem validar --fase revisar --req <REQ,...>
   ```
   Sin errores: todo en Pass, ningún Fail sin defecto, ningún defecto Crítico
   o Alto abierto.
5. Con el visto bueno del usuario: requisitos `Verificado` e historias
   `Verificada` (la versión no cambia).
6. Entregables profesionales:
   ```sh
   zoem exportar                # zoem/zoem.xlsx
   zoem exportar --formato md   # zoem/informe.md
   ```

**Puerta de salida:** `zoem validar --fase revisar` sin errores y entregables generados.
**Siguiente:** skill `desplegar` (opcional).
