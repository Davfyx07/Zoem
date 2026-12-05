---
id: REQ-NFR-001
tipo: No Funcional
titulo: Cifrado de Comunicaciones en Tránsito mediante TLS 1.3
version: "1.0"
fecha: "2026-12-04"
estado: Aprobado
fuente: Arquitecto de Seguridad / Auditoría Interna
necesidad: "NN-02: Proteger la confidencialidad e integridad de los datos sensibles."
declaracion: Durante toda transmisión de datos entre clientes externos y los servicios backend, la Plataforma deberá cifrar el canal utilizando exclusivamente TLS 1.3, rechazando TLS 1.2 o inferior.
prioridad: Must Have
riesgo: Alto
estabilidad: Alta
esfuerzo: 12
origen: [NN-02, POL-SEG-04]
depende_de: [REQ-FUN-001]
verificacion: Análisis
calidad: [Seguridad (Confidencialidad e Integridad)]
---

## Notas
Ejemplo tomado de la plantilla ISO.
