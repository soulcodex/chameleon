---
title: 'Servidores MCP y credenciales'
description: 'Define servidores MCP, elige cuáles habilitar y guarda referencias a credenciales en lugar de sus valores.'
---

Chameleon gestiona la configuración de los servidores MCP y permite habilitarlos
o deshabilitarlos. No inicia servidores ni ejecuta Docker. Tampoco inicia
sesiones OAuth ni comprueba si un servicio remoto está disponible.

Al aplicar la configuración mediante un adaptador, la herramienta puede iniciar
los servidores habilitados o conectarse a ellos. Ese comportamiento corresponde
a la herramienta que utiliza la configuración.

## Transportes compatibles

| Transporte        | Configuración                                                                                           |
| ----------------- | ------------------------------------------------------------------------------------------------------- |
| `stdio`           | Comando y argumentos. Opcionalmente, un directorio de trabajo dentro del harness y variables de entorno |
| `streamable-http` | URL HTTP(S) absoluta y autenticación opcional                                                           |

El transporte no depende de dónde se ejecute el servidor. Un servicio en tu red
local puede utilizar Streamable HTTP. El transporte antiguo HTTP+SSE no se
convierte automáticamente en uno compatible.

## Importa la configuración de un servidor

```sh
chameleon mcp add example --file ./example-mcp.yaml
```

El archivo debe contener la definición de un único servidor. Chameleon valida
su contenido, lo copia a `mcp.servers` en el manifiesto y conserva el archivo
original. El servidor se añade deshabilitado, aunque el archivo indique
`enabled: true`.

Por ejemplo, el archivo `example-mcp.yaml` puede contener:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/schemas/mcp-server.schema.json
transport: stdio
enabled: false
command: [example-mcp, --stdio]
cwd: .
environment:
  LOG_LEVEL: { literal: info }
  EXAMPLE_TOKEN: { env: EXAMPLE_TOKEN }
```

`example-mcp` es un comando de ejemplo. No presupone que tengas instalado un
programa con ese nombre. Los archivos YAML generados incluyen una referencia
a una versión concreta del esquema para que el editor pueda validarlos.

## Usa variables de entorno para las credenciales

Guarda referencias a variables de entorno en lugar de contraseñas o tokens.
Este fragmento del manifiesto utiliza una URL de ejemplo:

```yaml
mcp:
  servers:
    remote-example:
      transport: streamable-http
      enabled: false
      url: https://example.invalid/mcp
      auth:
        mode: headers
        headers:
          Authorization: { env: EXAMPLE_TOKEN, prefix: 'Bearer ' }
```

Los archivos del harness, los informes y los registros de los adaptadores
conservan las referencias, sin guardar los valores de las credenciales.
Chameleon no carga archivos `.env` ni utiliza sesiones OAuth guardadas.
La guía de cada [adaptador](/es/reference/adapters/) explica cómo se representan
las referencias y los modos de autenticación en la herramienta de destino.

## Habilita los servidores que vayas a utilizar

Consulta la lista con `chameleon mcp list`. Utiliza `chameleon mcp enable` y
`chameleon mcp disable` para cambiar qué servidores están habilitados en el
manifiesto. Estos comandos no inician servidores ni establecen conexiones.

Si falta una variable de entorno obligatoria, la validación muestra un error
para los servidores habilitados y una advertencia para los deshabilitados.
Que la variable esté disponible al validar no garantiza que la reciba después
el proceso que ejecute la herramienta.

La validación comprueba la estructura y las referencias de la configuración.
No prueba la conexión con el servidor ni comprueba si los permisos concedidos
son los mínimos necesarios.
