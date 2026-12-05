---
id: REQ-FUN-001
tipo: Funcional
titulo: Autenticación Multifactor y Emisión de Token de Sesión
version: "1.0"
fecha: "2026-12-04"
estado: Aprobado
fuente: Gerente de Operaciones / Oficial de Seguridad
necesidad: "NN-01: Garantizar que únicamente personal autorizado acceda a los módulos transaccionales del sistema."
declaracion: Cuando un usuario registrado ingrese sus credenciales válidas y el código OTP de segundo factor, el Sistema deberá autenticar su identidad y emitir un token de sesión JWT firmado con vigencia máxima de 15 minutos en un tiempo inferior a 1,5 segundos.
actores: [Usuario Registrado, Servicio de Identidad (IdP)]
precondiciones: El usuario posee una cuenta activa en estado 'Habilitado' y tiene configurado un dispositivo generador de códigos TOTP.
postcondiciones: Se registra el evento exitoso en la bitácora de auditoría.
prioridad: Must Have
riesgo: Alto
estabilidad: Alta
esfuerzo: 16
origen: [NN-01, BR-SEC-02]
verificacion: Prueba
calidad: [Seguridad (Autenticidad), Eficiencia de Desempeño (Comportamiento temporal)]
observaciones: Cumplir con RFC 7519 (JWT).
---

## Notas
Ejemplo tomado de la plantilla ISO.
