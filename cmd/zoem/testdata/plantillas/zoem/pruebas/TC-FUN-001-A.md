---
id: TC-FUN-001-A
requisito: REQ-FUN-001
modulo: Autenticación y Seguridad / Login
titulo: Inicio de sesión exitoso con credenciales válidas y código OTP
nivel: Sistema
tipo: Funcional
prioridad: Alta
esperado: HTTP 200 OK en < 1,5 s con token JWT de 15 minutos.
automatizada: true
archivo: tests/login_test.go
---

## Notas
Ejemplo tomado de la plantilla ISO.
