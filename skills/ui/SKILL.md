---
name: ui
description: Propone y acuerda el diseño visual (colores, tipografía, espaciado, componentes, UI/UX) en una página que se abre en el navegador, solo si el proyecto tiene interfaz (fase 4 de Zoem). Deja los tokens en zoem/ui/DESIGN.md.
---

# Diseño visual y UI/UX

Solo si el proyecto tiene interfaz. Si no, salta a `pruebas`.

## 1. Preguntar la base
Pregunta (una vez) qué prefiere el usuario:
- una skill de diseño instalada (p. ej. `apple-design`, `impeccable`,
  `frontend-design`, `minimalist-ui`, `shadcn`) — si elige una, cárgala y
  sigue sus reglas;
- una marca o guía existente (logo, colores, tipografía);
- o que propongas tú.

Guarda la elección en `zoem/constitucion.md`.

## 2. Propuesta en el navegador
Genera `zoem/ui/propuesta.html`, **un solo archivo autocontenido** (sin
servidor ni dependencias externas), con **2–3 direcciones visuales lado a
lado**. Cada dirección muestra:
- paleta con nombres de token (fondo, superficie, texto, primario, acento,
  éxito, error, aviso);
- escala tipográfica con texto real del producto;
- espaciado y radios;
- componentes: botón, campo, tarjeta, lista, estado vacío y error;
- modo claro y oscuro;
- **insignias de contraste WCAG** por cada par texto/fondo, calculadas en la
  propia página con JavaScript (AA ≥ 4.5:1 en texto normal, ≥ 3:1 en grande).

Ábrela: `xdg-open zoem/ui/propuesta.html` (Linux) u `open …` (macOS).

## 3. Iterar
El usuario comenta en el chat; regeneras la página. Nada de contraste en rojo
pasa a la versión final.

Tipografía: las fuentes SF de Apple solo están licenciadas para plataformas
Apple. En web usa `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`
o una libre como Inter.

## 4. Cierre
Escribe `zoem/ui/DESIGN.md` con los tokens elegidos (color, tipografía,
espaciado, radios, sombras, movimiento), los componentes y las reglas de
accesibilidad. Pide la aprobación del usuario.

**Puerta de salida:** dirección elegida, contraste AA en verde y DESIGN.md aprobado.
**Siguiente:** skill `pruebas`.
