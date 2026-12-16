---
title: 'Agentes'
description: 'Define el rol y el prompt de cada agente sin vincularlos a un modelo o una política de permisos.'
---

Cada agente se define en un archivo Markdown con un identificador de rol, una
descripción y un prompt. El modelo, el modo de ejecución y los permisos se eligen
en los ajustes del adaptador o se toman de los valores predeterminados de la
herramienta. El nombre del archivo no concede permisos al agente.

## Crea un agente

```sh
chameleon agent add architect
```

Por defecto, el comando crea `agents/architect.md`. Su ruta en el manifiesto es
relativa a `locations.agents.folder`. Puedes elegir tus propios identificadores
de rol, sin limitarte a una lista predefinida.

Edita el archivo Markdown para describir el trabajo del agente:

```md
---
type: Agent
id: architect
description: Revisa las responsabilidades de los módulos y la dirección de sus dependencias.
status: stable
---

Identifica el módulo responsable del comportamiento solicitado. Explica qué
consumidores se ven afectados y propone el menor cambio coherente antes de ampliar el alcance.
```

`type: Agent` indica el tipo de concepto de Open Knowledge Format (OKF).
El campo `id` lo añade Chameleon para identificar el rol. Es distinto de la
identidad del concepto OKF, que depende de la ruta relativa del archivo dentro
del paquete. Cambiar el nombre de la carpeta no cambia el identificador de rol.

## Usa un identificador distinto para cada rol

Dos agentes no pueden tener el mismo ID dentro del conjunto que gestiona
Chameleon, aunque sus archivos tengan nombres diferentes. La validación detecta
los duplicados antes de generar la configuración de un adaptador.

Un agente recién creado es un borrador. Añade contenido útil antes de utilizarlo
como agente activo.

## Sincroniza o elimina agentes

```sh
chameleon agent sync
chameleon agent delete architect
```

`agent sync` actualiza la lista del manifiesto a partir de los archivos de agentes
válidos. `agent delete` elimina el archivo registrado y su entrada en el manifiesto.
Estos comandos no eligen un modelo ni asignan permisos. Tampoco generan un prompt
completo a partir del nombre del agente.

## Genera la configuración de una herramienta

El adaptador convierte el ID, la descripción y el prompt al formato de la
herramienta. Los datos de procedencia que no tienen un campo equivalente se
conservan en el archivo original. Si un concepto no se puede representar,
Chameleon lo indica mediante un diagnóstico.

Consulta las [capacidades de los adaptadores](/es/reference/adapters/) antes de
aplicar la configuración.
