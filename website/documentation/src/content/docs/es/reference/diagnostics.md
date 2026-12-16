---
title: 'Validación y diagnósticos'
description: 'Interpreta los resultados de check y doctor y encuentra qué archivos debes corregir.'
---

`chameleon check` valida el harness sin conexión y sin modificar archivos.
`chameleon doctor` realiza la misma validación. No añade una función de reparación.

```sh
chameleon check
chameleon check --format json
chameleon doctor
```

## Qué se comprueba

- La estructura del manifiesto, los esquemas integrados, sus referencias y las carpetas
  configuradas.
- Que los recursos del manifiesto existan y sus rutas no salgan de los directorios permitidos.
- Los límites de Markdown, los metadatos, las reglas activas y los IDs de rol duplicados.
- La configuración de transporte, autenticación y variables de entorno de los servidores MCP.
- Los ámbitos y perfiles de skills, su correspondencia con el archivo de bloqueo y la integridad del
  contenido instalado.
- Los cambios inesperados en los archivos que gestiona el adaptador seleccionado y los destinos
  obligatorios del índice de reglas.

## Códigos de salida

| Código | Significado                                                                                   |
| ------ | --------------------------------------------------------------------------------------------- |
| `0`    | No se han encontrado errores                                                                  |
| `1`    | Se han encontrado incumplimientos de las reglas de validación o problemas en los recursos     |
| `2`    | La invocación no es válida o un error de entrada o salida ha impedido completar la validación |

Las advertencias se muestran por separado. Los diagnósticos JSON incluyen un
código estable, el nivel de gravedad, la ruta relativa o ubicación del recurso,
un mensaje y una indicación de cómo corregir el problema. Los resultados se
presentan siempre en un orden reproducible.

## Qué significa superar la validación

Una validación correcta indica que los archivos cumplen las comprobaciones
anteriores. No prueba que la configuración vaya a funcionar en todos sus aspectos
durante la ejecución.

La validación no descarga esquemas ni skills y tampoco consulta versiones remotas.
No inicia herramientas o servidores, repara archivos ni obtiene valores de credenciales.
Una variable disponible al validar puede no llegar al proceso que ejecute la
herramienta. Comprobar la integridad tampoco garantiza que una skill sea segura,
que un agente siga las reglas o que los permisos sean los mínimos necesarios.

Para consultar actualizaciones mediante la red, utiliza `skill check-updates`.
Antes de aplicar la configuración, revisa la guía del
[adaptador correspondiente](/es/reference/adapters/).

## Corrige el archivo que causa el problema

Si el manifiesto no coincide con los archivos del harness, corrige esa diferencia
en el origen. Resuelve los IDs duplicados y las colisiones del perfil antes de
generar la configuración. Revisa las ediciones locales de una skill antes de
actualizarla. Conserva los archivos del destino si no está claro quién los gestiona.

Si una escritura anterior quedó a medias, comprueba los archivos antes de decidir
cómo continuar. `check` informa de las inconsistencias que encuentra, pero no las
repara. Consulta [Resolución de problemas](/es/troubleshooting/).
