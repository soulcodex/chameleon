---
title: 'Qué archivos gestiona Chameleon'
description: 'Distingue tus archivos del harness, la configuración preparada y los archivos que utiliza cada herramienta.'
---

Chameleon separa los archivos que editas de la configuración que genera para
cada herramienta. Así puedes revisar el resultado antes de aplicarlo.

| Ubicación             | Qué contiene                                                                            | Cuándo cambia                                           |
| --------------------- | --------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| Tu harness            | El manifiesto, las reglas, los prompts y las skills                                     | Al editar los archivos o ejecutar un comando de gestión |
| Zona de preparación   | La configuración generada por el adaptador y los registros de los archivos que gestiona | Al ejecutar `sync` tras validar el harness              |
| Destino del adaptador | La configuración que utiliza la herramienta                                             | Al ejecutar `sync --apply`                              |

## Los archivos que editas

`chameleon.yaml` indica qué recursos incluye el harness y dónde se guardan.
Cada ruta se interpreta desde la base indicada en la
[referencia del manifiesto](/es/reference/manifest/#ubicaciones-y-rutas-relativas).
Las reglas y los prompts se escriben en Markdown.

En el caso de las skills, el manifiesto indica cuáles incluir.
`chameleon.skills.lock.json` registra las revisiones, la integridad y la
procedencia del contenido instalado. Chameleon genera este archivo. No lo
utilices como un segundo manifiesto ni lo edites a mano.

Las carpetas predeterminadas son `rules`, `agents`, `skills`, `adapters` y
`.chameleon`. [Cambiar una ubicación](/es/reference/manifest/#ubicaciones-y-rutas-relativas)
modifica cómo se interpretan las rutas. No mueve los archivos ni busca en la
carpeta anterior. Tampoco traslada los registros del adaptador.

## La zona de preparación permite revisar los cambios

`sync` genera el índice de reglas y prepara las skills del perfil seleccionado
con las versiones registradas en el archivo de bloqueo. Los archivos preparados
están separados de los que utiliza la herramienta. Editar o actualizar una skill
no la activa mediante un enlace simbólico a la zona de preparación.

Ni la validación ni `sync` buscan versiones nuevas en fuentes remotas. Descargar,
actualizar y aplicar la configuración son operaciones distintas que debes solicitar.

## Aplicar modifica el destino del adaptador

Al aplicar la configuración, Chameleon solo cambia los archivos y las claves
que gestiona el adaptador seleccionado. Conserva los demás ajustes y detiene la
operación si encuentra un destino ocupado por contenido ajeno o cambios
inesperados en los archivos que gestiona.

La herramienta utiliza la configuración aplicada. Sus efectos durante la
ejecución dependen de la herramienta y del adaptador. Consulta las
[guías de adaptadores](/es/reference/adapters/) para conocer sus destinos y efectos.

## Qué ocurre si una operación falla

Antes de escribir, los comandos que modifican contenido validan todos los cambios
previstos. Si esa validación falla, se conservan los archivos del harness, el
archivo de bloqueo, los paquetes y la configuración de destino. Las operaciones
remotas de descarga pueden usar la red y un directorio temporal privado durante
la validación.

Un error de entrada o salida durante la escritura es distinto. Chameleon se
detiene en el primer fallo e indica qué acciones se han completado, cuál ha
fallado y cuáles quedan pendientes. No garantiza que varios archivos cambien
como una sola operación ni deshace los cambios automáticamente. Revisa los
archivos antes de decidir cómo completar una operación que ha quedado a medias.
