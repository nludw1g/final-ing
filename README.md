# Exámen Final

Servidor HTTP simple escrito en Go para el exámen final de la materia "Ingeniería del Software".

## 🏗️ Desarrollo

Para desarrollar solo es necestario tener [Go](https://go.dev) instalado.

Para ejecutar el proyecto, solo basta con ejecutar el siguiente comando en una terminal dentro de la carpeta del proyecto:

```sh
go run .
```

## 🚀 Despliegue

Para desplegar el proyecto con [Docker](https://docker.com), ejecutar los siguientes comandos en orden dentro de la carpeta del proyecto:

1. `docker build -t final-tp-ing .` para construir la imagen del contenedor.
2. `docker run -p 8080:8080 final-tp-ing` una vez construida la imagen, para ejecutar el contenedor, mapeando el puerto 8080 del sistema al puerto 8080 dentro del contenedor.
