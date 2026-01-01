# OpenTelemetry AnyLogic processor

This is a log processor which enriches logs of the AnyLogic Cloud Executor
with information about the AnyLogic model, such as the name and version.

## Development

### Building the collector

Build the custom collector using the OpenTelemetry Collector Builder:

```bash
./ocb --config builder-config.yaml
```

This will create the `otelcol-anylogic` binary in the `otelcol-anylogic/` directory.

### Running for development

To run the log collector in development mode:

```bash
./otelcol-anylogic/otelcol-anylogic --config=config.yaml
```

This will tail logs from the `./testlogs/` directory.
