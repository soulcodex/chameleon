---
title: 'Resolución de problemas'
description: 'Identifica la causa de un error y corrige los archivos sin sobrescribir contenido ajeno.'
---

Revisa el comando que has ejecutado, la raíz del harness y la ruta del recurso
que aparece en el diagnóstico. Conserva los archivos y los ajustes que Chameleon
no gestiona.

## Un archivo Markdown supera el límite de líneas

Divide el contenido en archivos con una finalidad clara o establece otro límite
en `chameleon.yaml`. El recuento incluye los metadatos y las líneas en blanco.
Los límites específicos para rutas exactas deben ser positivos.

`max_lines: null` solo desactiva el límite de líneas. Las comprobaciones de
estructura y archivos gestionados siguen activas. Los archivos generados por
los adaptadores también deben respetar el límite que les corresponda.

## No se encuentra un archivo del manifiesto

Comprueba `locations.<concept>.folder` y la ruta relativa registrada en el
manifiesto. Cambiar una carpeta no mueve los archivos ni hace que Chameleon
busque en la ubicación anterior. Muévelos y sincroniza los recursos afectados.

Una regla guardada en la raíz del repositorio no se incorpora automáticamente
a la carpeta de reglas.

## Hay IDs duplicados o skills que coinciden en un perfil

Cada agente debe tener un ID único en el conjunto gestionado, aunque los archivos
tengan nombres distintos. Las skills se identifican por su ámbito e ID, pero un
perfil no puede generar dos skills con el mismo ID en el destino.

Cambia los identificadores o selecciona qué recursos incluir. Chameleon no da
prioridad automáticamente a un ámbito frente a otro.

## Falta una variable de entorno

Guarda referencias a credenciales, sin incluir sus valores en el manifiesto.
Si falta una variable obligatoria, los servidores MCP habilitados generan un
error y los deshabilitados una advertencia.

Una variable disponible durante la validación puede no llegar al proceso de la
herramienta. Chameleon no carga `.env` ni consulta sesiones OAuth guardadas.
Tampoco prueba la conexión con el servidor para resolver el problema.

## Una skill no coincide con el archivo de bloqueo

Utiliza `chameleon.skills.lock.json`, en la raíz del harness. Si falta un paquete
registrado, restáuralo con `skill install --locked`.

Si has modificado archivos descargados, la actualización se detiene para evitar
sobrescribirlos. No regeneres el archivo de bloqueo para dar por válida una
procedencia desconocida ni para descartar tus ediciones. Consulta
[Versiones de las skills](/es/skills/#conserva-las-versiones-en-un-único-archivo-de-bloqueo).

## Hay un conflicto al aplicar la configuración de un adaptador

Un archivo ajeno en el destino, cambios en un archivo gestionado o una clave de
configuración en conflicto pueden impedir la aplicación. Comprueba el destino
seleccionado y los registros que indican qué archivos gestiona el adaptador.

Si no hay registros, Chameleon no puede dar por hecho que le corresponde modificar
el contenido. Mover la carpeta de estado tampoco transfiere esos registros.
Conserva los ajustes desconocidos y consulta la guía del
[adaptador](/es/reference/adapters/) para resolver sus conflictos específicos.

## El adaptador no admite un transporte o un concepto

Utiliza una configuración que el adaptador pueda representar. No cambies el
nombre de SSE por Streamable HTTP ni elimines información sin entenderla para
que la exportación termine. Consulta las
[capacidades de los adaptadores](/es/reference/adapters/).

## Una operación ha escrito algunos archivos antes de fallar

Revisa las acciones completadas, fallidas y pendientes. Evita modificar los
mismos archivos desde varios procesos y comprueba el harness, la zona de
preparación y el destino del adaptador.

Chameleon se detiene en el primer error de escritura y no deshace los cambios
automáticamente. Tampoco reanuda una transacción de varios archivos ni deshace
los efectos que la herramienta ya haya producido durante la ejecución.
Valida de nuevo el estado antes de decidir qué cambios faltan por aplicar.
