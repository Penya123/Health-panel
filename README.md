# Health-panel

Panel web en Go para ver el estado de los servicios de un servidor. Lee una lista de servicios desde un archivo YAML, consulta su URL de salud y muestra el resultado en una página HTML y en JSON.

## Endpoints

| Ruta          | Descripción                                  |
|---------------|----------------------------------------------|
| `GET /`       | Panel HTML con el estado de cada servicio    |
| `GET /status` | Estado de los servicios en JSON              |
| `GET /health` | Salud del propio panel (`{"status":"ok"}`)   |

## Configuración

Copia el archivo de ejemplo y edítalo con tus servicios (`config.yaml` está en `.gitignore`):

```sh
cp config.example.yaml config.yaml
```

```yaml
servicios:
  - nombre: "Grafana"
    url: "http://localhost:3000/api/health"
```

Variables de entorno:

| Variable      | Por defecto     | Descripción                     |
|---------------|-----------------|---------------------------------|
| `PORT`        | `8080`          | Puerto en el que escucha        |
| `CONFIG_PATH` | `./config.yaml` | Ruta al archivo de configuración |

## Correr en local

Requiere Go 1.27+.

```sh
go run .
```

Con otro puerto u otra configuración:

```sh
PORT=8080 CONFIG_PATH=/ruta/a/config.yaml go run .
```

Luego abre http://localhost:8080 (o el puerto que hayas elegido).

## Tests

```sh
go test ./...
```

## Docker

Construir la imagen:

```sh
docker build -t health-panel .
```

`config.yaml` no se copia a la imagen, así que hay que montarlo al correr el contenedor:

```sh
docker run --rm --network host \ 
  -e PORT=8080 \
  -v "$(pwd)/config.yaml:/config.yaml:ro" \
  -e CONFIG_PATH=/config.yaml \
  health-panel
```

> Dentro del contenedor, `localhost` apunta al propio contenedor. Para vigilar servicios del host usa `--network host` o la IP/nombre del servicio en tu `config.yaml`.
