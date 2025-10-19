# neptune

![GitHub Tag](https://img.shields.io/github/v/tag/kamikazechaser/neptune)

A lightweight RPC tracker designed to monitor Celo Community RPCs uptime and report on stats per epoch.

### Prerequisites

- TimescaleDB OSS (PostgreSQL 17)
- Docker
- Access to an RPC node

### Running

#### 1. Update config values

See `.env.example` on how to override default values defined in `config.toml`
using env variables. Alternatively, mount your own config.toml either during
build time or Docker runtime.

A webhook needs to be sent to `/api/v1/callback/$CALLBACK_SECRET` to trigger the end of an epoch.

### 2. Run the service

```bash
docker compose -f docker-compose.prod.yaml up -d
```

## License

[AGPL-3.0](LICENSE).