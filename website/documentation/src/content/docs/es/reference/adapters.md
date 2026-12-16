---
title: 'Adaptadores'
description: 'Consulta cómo se transforma tu harness en la configuración de una herramienta y qué puede representar cada adaptador.'
sidebar:
  label: Visión general
---

Los adaptadores convierten las reglas, los prompts de agentes, las skills y las
definiciones MCP del harness al formato de configuración de cada herramienta.
Cada adaptador indica qué conceptos puede representar y notifica los que no admite.

## Elige un adaptador

Consulta la guía de tu herramienta para conocer dónde se escribe la configuración,
qué archivos gestiona Chameleon y qué efectos tiene aplicarla:

| Adaptador | Guía                                                                             |
| --------- | -------------------------------------------------------------------------------- |
| OpenCode  | [Configuración, servidores MCP y resolución de conflictos](/es/guides/opencode/) |

El adaptador no sustituye los archivos originales del harness. Los modelos y
permisos propios de una herramienta se configuran por separado de los prompts.
Los datos de procedencia sin un campo equivalente en el destino se conservan
en los archivos originales.

## Revisa las incompatibilidades

Si un transporte, una política o un metadato no es compatible, Chameleon informa
del problema. No lo descarta ni lo convierte a otro protocolo sin indicarlo.
El transporte antiguo SSE, por ejemplo, no se interpreta como Streamable HTTP.

## Distingue la validación de la aplicación

Comprobar la configuración de destino es una operación de solo lectura. No
inicia la herramienta ni prueba conexiones. Tampoco consulta sesiones OAuth guardadas.
Una validación correcta tampoco garantiza qué ajuste prevalecerá entre las
políticas de proyecto y de sistema.

Aplicar la configuración sí modifica el destino del adaptador. La herramienta
puede iniciar los servidores MCP habilitados o conectarse a ellos cuando la
utilice. Revisa los efectos descritos en su guía antes de aplicar cambios.
