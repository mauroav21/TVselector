# TVSelector

Gestor compartido de películas y series — arquitectura serverless en AWS.

- **Backend**: Rust (axum + `lambda_http`), un solo Lambda ARM64 detrás de API Gateway HTTP API. DynamoDB (single-table) en vez de Postgres.
- **Frontend**: Next.js (App Router) exportado como sitio estático (`output: 'export'`), servido desde S3 + CloudFront.
- **Infra**: AWS CDK (TypeScript), gestionado con pnpm.
- **Dominio**: `tv.mauroav.dev` (DNS en Cloudflare, no Route53 — ver más abajo).

## Estructura

```
backend-rust/    # Cargo workspace: domain, repo-dynamo, tmdb-client, api (el binario Lambda)
frontend-next/   # Next.js, exportado como estático
infra/           # CDK: DataStack, ApiStack, CertStack, WebStack
```

## Desarrollo local

Requiere Docker (para DynamoDB Local y para compilar el Lambda de Rust sin necesitar un toolchain nativo instalado).

```bash
pnpm install

# 1) DynamoDB Local
docker compose -f docker-compose.dev.yml up -d
pnpm --filter infra local-table

# 2) Backend Rust — compilar/probar dentro de Docker (evita instalar MSVC/gcc en Windows)
docker run --rm -v "$(pwd)/backend-rust:/code" -w /code ghcr.io/cargo-lambda/cargo-lambda:latest cargo test --workspace

# correr localmente con cargo-lambda watch (requiere toolchain nativo — ver nota abajo)
cd backend-rust/crates/api
cargo lambda watch --env-file ../../.env.local

# 3) Frontend
cd frontend-next
cp .env.local.example .env.local   # apunta a http://localhost:9000 (cargo lambda watch)
pnpm dev
```

> Nota Windows: compilar Rust nativamente requiere un linker (MSVC Build Tools o
> el toolchain GNU de Rust). Si no está instalado, usa el contenedor Docker de
> `cargo-lambda` para `cargo check`/`cargo test`/`cargo lambda build` en vez de
> instalarlo en el host.

## Tests

```bash
# Rust (dentro de Docker o con un toolchain nativo instalado)
cargo test --workspace                     # unit + proptest
cargo test -- --ignored                     # integración contra DynamoDB Local (requiere paso 1 de arriba)

# Frontend
pnpm --filter frontend-next test
```

## Despliegue a AWS

```bash
export AWS_PROFILE=tvselector

pnpm --filter infra cdk bootstrap aws://<ACCOUNT_ID>/us-east-1

# 1. DynamoDB
pnpm --filter infra cdk deploy TvSelectorDataStack

# 2. Backend Lambda + API Gateway
pnpm --filter infra cdk deploy TvSelectorApiStack
# Reemplaza los parámetros SSM placeholder con los valores reales:
aws ssm put-parameter --name /tvselector/jwt_secret --type SecureString --overwrite --value "<random-secret>"
aws ssm put-parameter --name /tvselector/tmdb_api_key --type SecureString --overwrite --value "<tmdb-bearer-token>"

# 3. Certificado ACM (DNS en Cloudflare, no Route53 — validación manual)
pnpm --filter infra cdk deploy TvSelectorCertStack
# Este paso queda "CREATE_IN_PROGRESS" hasta que agregues el CNAME de validación en Cloudflare:
aws acm list-certificates --region us-east-1
aws acm describe-certificate --certificate-arn <arn> --region us-east-1
# copia el CNAME (name -> value) a Cloudflare como DNS-only (nube gris, sin proxy)

# 4. Build del frontend (usa la URL real de API Gateway del paso 2)
cd frontend-next && pnpm build   # genera frontend-next/out/

# 5. S3 + CloudFront
pnpm --filter infra cdk deploy TvSelectorWebStack
# Agrega en Cloudflare: tv -> CNAME -> <dxxxx.cloudfront.net> (DNS-only, nube gris)
```

## Diseño

Paleta y tipografía inspiradas en [mauroav.dev](https://mauroav.dev): fuentes
Geist/Geist Mono, azul de acento `#0071e3`/`#2997ff`, superficies zinc en modo
oscuro, `#f5f5f7` en modo claro. Ver `frontend-next/app/globals.css`.
