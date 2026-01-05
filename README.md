# OpenTelemetry AnyLogic processor

This is a log processor which enriches logs of the AnyLogic Cloud Executor
with information about the AnyLogic model, such as the name and version.

## Development

### Building the collector

This project is built using the OpenTelemetry Collector Builder (ocb).
See [Build your own collector](https://opentelemetry.io/docs/collector/extend/ocb/).

To build run:

```bash
./ocb --config builder-config.yaml
```

This will create the `otelcol-anylogic` binary in the `build/` directory.

### Running

1. Edit/copy the `config.yaml` file.
2. Run the collector:

```bash
./build/otelcol-anylogic --config=config.yaml
```

This will tail logs from the `./testlogs/` directory.

## Deployment

1. Copy the `config.yaml` to `config.production.yaml` and adjust it to your needs.
2. Build and push the container image:

```
podman build --tag ghcr.io/zenmo/otelcol-anylogic:latest .
podman push ghcr.io/zenmo/otelcol-anylogic:latest
```

3. In `/home/alcadm/alc/controller/applications.json`, change the 
configuration of the AnyLogic executor to mount a directory to write logs to:

```json
{
  "name": "executor",
  "volumes": [
    {
      "host": "executor/log",
      "container": "/var/log/executor"
    }
  ]
}
```

4. Restart the executor.

```bash
docker stop executor \
    && docker rm executor \
    && docker restart controller
```

5. Run the otelcol container on the AnyLogic private cloud instance,
mounting the same log directory:

```bash
docker pull ghcr.io/zenmo/otelcol-anylogic:latest
docker stop otelcol
docker rm otelcol
docker run \
    --env ANYLOGIC_API_KEY=00000000-0000-0000-0000-000000000000 \
    --detach \
    --name otelcol \
    --volume /home/alcadm/alc/cache/executor/log:/var/log/executor \
    --restart unless-stopped \
    ghcr.io/zenmo/otelcol-anylogic:latest
```
