---
title: 'Markdown y OKF'
description: 'Consulta cómo se cuentan las líneas, qué metadatos necesitan las reglas y qué campos añade Chameleon a OKF.'
---

Las reglas y los prompts se escriben en Markdown. Antes de guardar cambios,
Chameleon valida tanto los archivos fuente como el Markdown que va a generar.
Conserva el contenido que no gestiona.

## Cómo se cuentan las líneas

El límite predeterminado es de 300 líneas por archivo. Cuentan todas las líneas,
incluidos los metadatos iniciales, las líneas en blanco y los delimitadores de
bloques de código. Un salto CRLF cuenta como un único salto de línea. El salto
final del archivo no añade una línea vacía al recuento.

Chameleon no recorta ni divide los archivos automáticamente. Tampoco ofrece
una opción para forzar la escritura e ignorar el límite.

`markdown.max_lines: null` desactiva únicamente el límite de líneas de los
archivos fuente y generados. Se siguen comprobando la estructura y los archivos
que gestiona Chameleon. Los límites de `markdown.overrides` para rutas exactas
se aplican cuando el límite global está activado.

`AGENTS.md`, `ROUTER.md` y los demás archivos Markdown generados deben respetar
el límite que les corresponda. Los archivos Markdown que estén fuera del
conjunto de recursos gestionados no se incorporan automáticamente al harness.

## Open Knowledge Format

Chameleon utiliza Open Knowledge Format (OKF) v0.3. Un concepto OKF necesita el
campo `type` y se identifica por su ruta relativa dentro del paquete.
Chameleon interpreta los valores según YAML 1.2 Core y detecta las claves duplicadas.

| Recurso                   | Metadatos                                                                                         |
| ------------------------- | ------------------------------------------------------------------------------------------------- |
| Regla                     | `type: Guidance`, descripción y condiciones de aplicación para incluirla como activa en el índice |
| Agente                    | `type: Agent`, `id` de rol, descripción y prompt                                                  |
| Skill                     | Sus metadatos de `SKILL.md` y recursos. No tiene que ser un concepto OKF                          |
| `AGENTS.md` / `ROUTER.md` | Pueden ser archivos Markdown sin metadatos                                                        |

El campo `id` de un agente es una extensión de Chameleon, distinta de la identidad
del concepto OKF. Los campos `x-chameleon-when` y `x-chameleon-unless` también son
extensiones de Chameleon y describen cuándo consultar u omitir una regla.
Un bloque de metadatos que solo contiene `id` no define por sí mismo un concepto OKF.

## Borradores y contenido activo o retirado

Los archivos nuevos pueden registrarse como borradores válidos sin utilizarse
como instrucciones activas. Añade una descripción, condiciones de aplicación y
contenido útil antes de activarlos. El contenido retirado no se exporta como activo.

Chameleon conserva los metadatos que no reconoce y el contenido que no se ha
modificado. No deduce un modelo, permisos ni un prompt completo a partir del
nombre de un archivo.

## Advertencias y errores

Un enlace roto entre documentos o la ausencia de un metadato opcional de OKF
pueden generar una advertencia. En cambio, que falte un recurso del manifiesto,
se repita el ID de un agente o no exista un destino obligatorio del índice de
reglas son errores de validación.

Chameleon exige algunas condiciones adicionales para gestionar los recursos.
No son requisitos generales de OKF, y superar la validación de Chameleon no
equivale a una certificación completa del formato.
