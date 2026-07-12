# Design Document — movies-series-manager

> **Nota de arquitectura (actualizada):** este documento describe el diseño *original* (Go/Gin/GORM/PostgreSQL + Angular + OMDb) usado para especificar el comportamiento del producto. El sistema fue reescrito a una arquitectura serverless en AWS — **Rust (axum) en Lambda + DynamoDB + Next.js estático en S3/CloudFront**, usando **TMDB** (no OMDb) como proxy de búsqueda — ver `README.md` en la raíz del repo para la arquitectura actual. Las 20 Correctness Properties de más abajo siguen siendo el contrato de comportamiento válido; solo cambió la implementación que las satisface (p. ej. la unicidad de `id_imdb` por usuario ahora se aplica con un item de bloqueo transaccional en DynamoDB en vez de una constraint UNIQUE de Postgres, y el `id` de MediaItem es un ULID string en vez de un entero serial).

## Overview

`movies-series-manager` es una aplicación web full-stack que permite a dos usuarios (una pareja) gestionar conjuntamente su lista de películas y series. El sistema se compone de:

- **Backend**: API REST en Go con el framework Gin y GORM como ORM, conectado a PostgreSQL. Expone endpoints de autenticación, proxy hacia la API de IMDb (OMDb) y CRUD de MediaItems. La autenticación se basa en JWT con expiración de 24 horas.
- **Frontend**: SPA en Angular 17+ con componentes standalone, Signals para estado reactivo, RxJS para la búsqueda con debounce, y Tailwind CSS para el diseño Dark Mode estilo Netflix.

El backend actúa como proxy hacia la API externa de IMDb (implementada a través de OMDb API, que es la API pública más accesible compatible con datos de IMDb) para ocultar la API Key al cliente.

### Decisiones de diseño clave

- **OMDb API como proxy IMDb**: La API oficial de IMDb (AWS Data Exchange) requiere suscripción empresarial. OMDb API es la alternativa pública estándar que devuelve datos de IMDb (incluyendo `imdbID`, título, tipo y poster). El backend abstrae esta dependencia detrás del endpoint `/search`.
- **JWT stateless**: No se mantiene estado de sesión en el servidor. La validación es puramente criptográfica con `golang-jwt/jwt/v5`.
- **Signals + computed() para filtros**: Los filtros locales no generan peticiones HTTP; se derivan reactivamente del estado en memoria usando `computed()` de Angular Signals.
- **Separación de responsabilidades**: El backend no conoce la lógica de filtrado del cliente; el cliente no conoce la API Key de IMDb.

---

## Architecture

```mermaid
graph TB
    subgraph Client ["Angular SPA (Frontend)"]
        A[SearchBar Component] -->|debounce 400ms| B[MediaService]
        C[FilterPanel Component] -->|computed signals| D[MediaListComponent]
        B -->|HTTP| E[API Interceptor / JWT]
    end

    subgraph Backend ["Go / Gin (Backend)"]
        F[Auth Router\n/register /login] --> G[AuthHandler]
        H[Protected Router\n/search /media] --> I[JWT Middleware]
        I --> J[SearchHandler]
        I --> K[MediaHandler]
        G --> L[UserRepository]
        K --> M[MediaRepository]
        J --> N[IMDb Proxy Service]
    end

    subgraph Data ["Persistence"]
        L --> O[(PostgreSQL\nusers)]
        M --> P[(PostgreSQL\nmedia_items)]
    end

    subgraph External ["External"]
        N -->|HTTPS + API Key| Q[OMDb API]
    end

    E -->|HTTPS REST| H
    E -->|HTTPS REST| F
```

### Flujo de autenticación

```mermaid
sequenceDiagram
    participant C as Angular Client
    participant B as Gin Backend
    participant DB as PostgreSQL

    C->>B: POST /register {email, password}
    B->>DB: INSERT user (bcrypt hash)
    DB-->>B: OK
    B-->>C: 201 {email}

    C->>B: POST /login {email, password}
    B->>DB: SELECT user WHERE email=?
    DB-->>B: user record
    B->>B: bcrypt.CompareHashAndPassword
    B-->>C: 200 {token: JWT}

    C->>B: GET /media (Authorization: Bearer JWT)
    B->>B: JWT Middleware: validate signature + expiry
    B->>DB: SELECT media_items WHERE user_id=?
    DB-->>B: []MediaItem
    B-->>C: 200 [{...}, ...]
```

---

## Components and Interfaces

### Backend — Estructura de paquetes

```
backend/
├── main.go
├── config/
│   └── config.go          # Variables de entorno (DB_DSN, JWT_SECRET, OMDB_API_KEY)
├── middleware/
│   └── auth.go            # JWT middleware para Gin
├── handlers/
│   ├── auth.go            # RegisterHandler, LoginHandler
│   ├── search.go          # SearchHandler (proxy IMDb/OMDb)
│   └── media.go           # MediaHandler (CRUD)
├── models/
│   ├── user.go            # User struct + GORM tags
│   └── media_item.go      # MediaItem struct + GORM tags
├── repositories/
│   ├── user_repo.go       # UserRepository interface + implementación
│   └── media_repo.go      # MediaRepository interface + implementación
├── services/
│   └── imdb_proxy.go      # IMDbProxyService: llama a OMDb API
└── router/
    └── router.go          # Configuración de rutas Gin
```

### Backend — Interfaces Go

```go
// repositories/user_repo.go
type UserRepository interface {
    Create(user *models.User) error
    FindByEmail(email string) (*models.User, error)
}

// repositories/media_repo.go
type MediaRepository interface {
    Create(item *models.MediaItem) error
    FindAllByUserID(userID uint) ([]models.MediaItem, error)
    FindByIDAndUserID(id uint, userID uint) (*models.MediaItem, error)
    Update(item *models.MediaItem) error
    Delete(id uint, userID uint) error
}

// services/imdb_proxy.go
type IMDbProxyService interface {
    Search(query string) ([]SearchResult, error)
}

type SearchResult struct {
    ImdbID   string  `json:"id_imdb"`
    Title    string  `json:"titulo"`
    Type     string  `json:"tipo"`      // "movie" | "series"
    PosterURL *string `json:"poster_url"` // null si no disponible
}
```

### Backend — Endpoints REST

| Método | Ruta | Auth | Descripción |
|--------|------|------|-------------|
| POST | `/register` | No | Registro de usuario |
| POST | `/login` | No | Login, devuelve JWT |
| GET | `/search?q=` | JWT | Proxy búsqueda IMDb |
| GET | `/media` | JWT | Lista MediaItems del usuario |
| POST | `/media` | JWT | Crear MediaItem |
| PATCH | `/media/:id` | JWT | Actualizar status o rating |
| DELETE | `/media/:id` | JWT | Eliminar MediaItem |

### Frontend — Estructura de módulos

```
frontend/src/app/
├── core/
│   ├── interceptors/
│   │   └── auth.interceptor.ts    # Añade Authorization header
│   ├── guards/
│   │   └── auth.guard.ts          # Protege rutas Angular
│   └── services/
│       ├── auth.service.ts        # Login, register, JWT storage
│       └── media.service.ts       # CRUD MediaItems + búsqueda
├── features/
│   ├── auth/
│   │   ├── login/
│   │   └── register/
│   └── media/
│       ├── media-list/            # Componente principal con signals
│       ├── media-card/            # Card individual de MediaItem
│       ├── search-bar/            # SearchBar con debounce RxJS
│       └── filter-panel/          # FilterPanel con computed signals
└── shared/
    └── models/
        ├── user.model.ts
        └── media-item.model.ts
```

### Frontend — Interfaces TypeScript

```typescript
// shared/models/media-item.model.ts
export interface MediaItem {
  id: number;
  id_imdb: string;
  titulo: string;
  tipo: 'movie' | 'series';
  poster_url: string | null;
  status: 'pendiente' | 'visto';
  rating: number | null; // 1–5 | null
  user_id: number;
}

export interface SearchResult {
  id_imdb: string;
  titulo: string;
  tipo: 'movie' | 'series';
  poster_url: string | null;
}

export type FilterTipo = 'todos' | 'movie' | 'series';
export type FilterStatus = 'todos' | 'pendiente' | 'visto';
```

### Frontend — Estado reactivo (Signals)

```typescript
// features/media/media-list/media-list.component.ts
export class MediaListComponent {
  // Estado base
  private allItems = signal<MediaItem[]>([]);
  filterTipo = signal<FilterTipo>('todos');
  filterStatus = signal<FilterStatus>('todos');

  // Derivado sin HTTP request
  filteredItems = computed(() => {
    let items = this.allItems();
    if (this.filterTipo() !== 'todos') {
      items = items.filter(i => i.tipo === this.filterTipo());
    }
    if (this.filterStatus() !== 'todos') {
      items = items.filter(i => i.status === this.filterStatus());
    }
    return items;
  });
}
```

### Frontend — SearchBar con debounce

```typescript
// features/media/search-bar/search-bar.component.ts
export class SearchBarComponent implements OnInit, OnDestroy {
  searchControl = new FormControl('');
  results = signal<SearchResult[]>([]);
  isLoading = signal(false);
  error = signal<string | null>(null);

  ngOnInit() {
    this.searchControl.valueChanges.pipe(
      debounceTime(400),
      distinctUntilChanged(),
      tap(query => {
        if (!query || query.length < 2) {
          this.results.set([]);
          this.error.set(null);
          this.isLoading.set(false);
        }
      }),
      filter(query => !!query && query.length >= 2),
      tap(() => this.isLoading.set(true)),
      switchMap(query =>
        this.mediaService.search(query).pipe(
          catchError(err => {
            this.error.set(err.message ?? 'Error en la búsqueda');
            return of([]);
          })
        )
      ),
      takeUntilDestroyed(this.destroyRef)
    ).subscribe(results => {
      this.results.set(results);
      this.isLoading.set(false);
    });
  }
}
```

---

## Data Models

### PostgreSQL — Esquema

```sql
-- Tabla users
CREATE TABLE users (
    id         SERIAL PRIMARY KEY,
    email      VARCHAR(255) NOT NULL UNIQUE,
    password   VARCHAR(255) NOT NULL,           -- bcrypt hash
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ                       -- soft delete GORM
);

-- Tabla media_items
CREATE TABLE media_items (
    id         SERIAL PRIMARY KEY,
    user_id    INTEGER      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    id_imdb    VARCHAR(20)  NOT NULL,
    titulo     VARCHAR(500) NOT NULL,
    tipo       VARCHAR(10)  NOT NULL CHECK (tipo IN ('movie', 'series')),
    poster_url TEXT,                             -- NULL si no disponible
    status     VARCHAR(20)  NOT NULL DEFAULT 'pendiente'
                            CHECK (status IN ('pendiente', 'visto')),
    rating     SMALLINT     CHECK (rating BETWEEN 1 AND 5),  -- NULL si sin valorar
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,                      -- soft delete GORM
    CONSTRAINT uq_user_imdb UNIQUE (user_id, id_imdb)
);
```

### Go — GORM Models

```go
// models/user.go
type User struct {
    gorm.Model
    Email    string `gorm:"uniqueIndex;not null;size:255" json:"email"`
    Password string `gorm:"not null;size:255"             json:"-"`
}

// models/media_item.go
type MediaItem struct {
    gorm.Model
    UserID    uint    `gorm:"not null;index"                          json:"user_id"`
    ImdbID    string  `gorm:"not null;size:20;uniqueIndex:uq_user_imdb" json:"id_imdb"`
    Titulo    string  `gorm:"not null;size:500"                        json:"titulo"`
    Tipo      string  `gorm:"not null;size:10"                         json:"tipo"`
    PosterURL *string `gorm:"type:text"                                json:"poster_url"`
    Status    string  `gorm:"not null;default:pendiente;size:20"       json:"status"`
    Rating    *int    `gorm:"type:smallint"                            json:"rating"`
}
```

### JWT Payload

```json
{
  "sub": "42",
  "email": "user@example.com",
  "exp": 1700000000,
  "iat": 1699913600
}
```

### Request / Response DTOs

```go
// handlers/auth.go
type RegisterRequest struct {
    Email    string `json:"email"    binding:"required,email"`
    Password string `json:"password" binding:"required,min=8,max=72"`
}

type LoginRequest struct {
    Email    string `json:"email"    binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

// handlers/media.go
type CreateMediaRequest struct {
    ImdbID    string  `json:"id_imdb"    binding:"required"`
    Titulo    string  `json:"titulo"     binding:"required"`
    Tipo      string  `json:"tipo"       binding:"required,oneof=movie series"`
    PosterURL *string `json:"poster_url"`
}

type PatchMediaRequest struct {
    Status *string `json:"status" binding:"omitempty,oneof=pendiente visto"`
    Rating *int    `json:"rating" binding:"omitempty,min=1,max=5"`
}
```

---

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Registro con datos válidos siempre crea usuario

*For any* email con formato válido y contraseña entre 8 y 72 caracteres, el endpoint POST `/register` SHALL devolver HTTP 201 con el email del usuario creado en el cuerpo de la respuesta.

**Validates: Requirements 1.1**

---

### Property 2: Email duplicado siempre retorna 409

*For any* email válido, si se registra una vez con éxito, intentar registrar el mismo email una segunda vez SHALL devolver HTTP 409, independientemente de la contraseña usada en el segundo intento.

**Validates: Requirements 1.2**

---

### Property 3: Validación de campos de registro rechaza entradas inválidas

*For any* combinación de email malformado o contraseña fuera del rango 8–72 caracteres, el endpoint POST `/register` SHALL devolver HTTP 422.

**Validates: Requirements 1.3**

---

### Property 4: Round-trip registro → login produce JWT con expiración de 24 horas

*For any* par (email válido, contraseña válida), si el usuario se registra exitosamente y luego hace login con las mismas credenciales, el JWT devuelto SHALL tener `exp - iat == 86400` segundos exactos.

**Validates: Requirements 1.4, 1.5**

---

### Property 5: Credenciales inválidas siempre retornan 401 sin revelar el campo incorrecto

*For any* usuario registrado, intentar login con una contraseña incorrecta SHALL devolver HTTP 401 con un mensaje que no especifique si el error es en el email o en la contraseña.

**Validates: Requirements 1.6**

---

### Property 6: Las contraseñas se almacenan siempre como bcrypt hashes

*For any* contraseña enviada en el registro, el valor almacenado en la base de datos SHALL ser un hash bcrypt (formato `$2a$` o `$2b$`) y SHALL NOT ser igual al valor en texto plano.

**Validates: Requirements 1.7**

---

### Property 7: Endpoints protegidos rechazan requests sin JWT válido

*For any* endpoint bajo `/media` o `/search`, una petición sin cabecera `Authorization: Bearer <token>` válida SHALL devolver HTTP 401, independientemente del método HTTP o el cuerpo de la petición.

**Validates: Requirements 2.1, 2.4, 2.5**

---

### Property 8: El proxy mapea resultados correctamente y limita a 10

*For any* respuesta de la API externa con N resultados (N ≥ 0), la función de mapeo del IMDb_Proxy SHALL producir un array de longitud `min(N, 10)` donde cada elemento contiene los campos `id_imdb`, `titulo`, `tipo` (con valor `movie` o `series`) y `poster_url` (string o null).

**Validates: Requirements 3.2, 3.3**

---

### Property 9: Queries inválidas al proxy siempre retornan 400

*For any* string de longitud 0 o mayor a 100 caracteres, o cuando el parámetro `q` está ausente, el endpoint GET `/search` SHALL devolver HTTP 400.

**Validates: Requirements 3.4**

---

### Property 10: La API Key nunca aparece en ninguna respuesta del proxy

*For any* query enviada a GET `/search`, independientemente del resultado (éxito, error 400, error 502), la API Key de OMDb SHALL NOT aparecer en ningún header ni en el cuerpo de la respuesta.

**Validates: Requirements 3.6**

---

### Property 11: Crear MediaItem siempre produce status=pendiente y rating=null

*For any* combinación válida de `{id_imdb, titulo, tipo, poster_url}`, el endpoint POST `/media` SHALL crear un MediaItem con `status = "pendiente"` y `rating = null`, y devolver HTTP 201 con el MediaItem completo en el cuerpo.

**Validates: Requirements 4.1**

---

### Property 12: id_imdb duplicado para el mismo usuario siempre retorna 409

*For any* MediaItem creado exitosamente por un usuario, intentar crear otro MediaItem con el mismo `id_imdb` para ese mismo usuario SHALL devolver HTTP 409.

**Validates: Requirements 4.2, 8.3**

---

### Property 13: Round-trip crear → listar preserva todos los MediaItems del usuario

*For any* conjunto de N MediaItems válidos creados por un usuario, el endpoint GET `/media` SHALL devolver exactamente esos N items (ni más ni menos), y cada item SHALL contener todos los campos originales sin modificación.

**Validates: Requirements 4.4**

---

### Property 14: PATCH con valores válidos actualiza el campo y retorna 200

*For any* MediaItem existente, un PATCH con `status` en `{pendiente, visto}` o con `rating` en `{1, 2, 3, 4, 5}` SHALL devolver HTTP 200 con el MediaItem actualizado reflejando el nuevo valor.

**Validates: Requirements 4.5, 4.7**

---

### Property 15: PATCH con valores inválidos siempre retorna 422

*For any* MediaItem existente, un PATCH con un `status` que no sea `pendiente` ni `visto`, o con un `rating` fuera del rango [1, 5], SHALL devolver HTTP 422.

**Validates: Requirements 4.6, 4.8**

---

### Property 16: Round-trip crear → eliminar → verificar ausencia

*For any* MediaItem creado exitosamente, al enviarse DELETE `/media/{id}` SHALL devolver HTTP 204, y una petición posterior a ese mismo `{id}` SHALL devolver HTTP 404.

**Validates: Requirements 4.9, 4.10**

---

### Property 17: Acceso a MediaItem de otro usuario siempre retorna 403

*For any* MediaItem perteneciente al usuario A, cualquier petición PATCH o DELETE enviada por el usuario B (distinto de A) SHALL devolver HTTP 403.

**Validates: Requirements 4.11**

---

### Property 18: El debounce garantiza como máximo una petición por ráfaga de teclas

*For any* secuencia de N pulsaciones de teclado en el SearchBar donde todas ocurren dentro de una ventana de 400ms, el Client SHALL enviar exactamente 1 petición HTTP al endpoint `/search` (no N peticiones).

**Validates: Requirements 5.1, 5.2**

---

### Property 19: El filtrado local es correcto y no genera peticiones HTTP

*For any* lista de MediaItems en memoria y cualquier combinación de filtros `(filterTipo, filterStatus)`, el resultado de `filteredItems` computed SHALL contener exactamente los items que satisfacen ambas condiciones simultáneamente (AND logic), y SHALL NOT generar ninguna petición HTTP adicional.

**Validates: Requirements 6.3, 6.4, 6.5, 6.6**

---

### Property 20: Las cards renderizan todos los campos de un MediaItem

*For any* MediaItem (incluyendo aquellos con `rating = null` y `poster_url = null`), el componente `MediaCardComponent` SHALL renderizar el `titulo`, `tipo`, `status`, y SHALL mostrar `"–"` cuando `rating` es null.

**Validates: Requirements 7.2**

---

## Error Handling

### Backend — Estrategia de errores

Todos los errores se devuelven como JSON con la estructura:

```json
{ "error": "mensaje descriptivo" }
```

| Situación | HTTP Status | Comportamiento |
|-----------|-------------|----------------|
| Email duplicado en registro | 409 | `{"error": "email already registered"}` |
| Validación de campos fallida | 422 | `{"error": "campo X: descripción"}` |
| Credenciales inválidas | 401 | `{"error": "invalid credentials"}` (sin especificar campo) |
| JWT ausente o malformado | 401 | `{"error": "unauthorized"}` |
| JWT expirado | 401 | `{"error": "token expired"}` |
| MediaItem no encontrado | 404 | `{"error": "not found"}` |
| MediaItem de otro usuario | 403 | `{"error": "forbidden"}` |
| id_imdb duplicado para usuario | 409 | `{"error": "item already in list"}` |
| OMDb API error / unreachable | 502 | `{"error": "upstream service unavailable"}` |
| Error de base de datos | 500 | `{"error": "internal server error"}` + log server-side |

### Middleware de errores en Gin

```go
// middleware/error_handler.go
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        if len(c.Errors) > 0 {
            err := c.Errors.Last()
            // mapear AppError → HTTP status + JSON
        }
    }
}
```

### Frontend — Manejo de errores HTTP

El `AuthInterceptor` captura respuestas 401 y redirige al login. Los errores de búsqueda y CRUD se muestran en el componente correspondiente mediante signals de error. Los errores de red se distinguen de los errores de aplicación usando `instanceof HttpErrorResponse`.

---

## Testing Strategy

### Backend (Go)

**Unit tests** con `testing` estándar de Go y `testify`:
- `handlers/auth_test.go`: Registro, login, validaciones de campos (ejemplos concretos)
- `handlers/media_test.go`: CRUD, validaciones de status/rating, ownership
- `handlers/search_test.go`: Proxy, validación de query, manejo de errores OMDb
- `middleware/auth_test.go`: JWT válido, expirado, malformado, ausente
- `services/imdb_proxy_test.go`: Mapeo de resultados, límite de 10, poster null

**Mocks**: Las interfaces `UserRepository`, `MediaRepository` e `IMDbProxyService` se mockean con `testify/mock` para aislar la lógica de handlers de la capa de persistencia.

**Property-based tests** con [`pgregory.net/rapid`](https://github.com/pgregory/rapid) (biblioteca PBT para Go):
- Cada property test ejecuta mínimo **100 iteraciones**
- Tag de referencia en cada test: `// Feature: movies-series-manager, Property N: <texto de la propiedad>`
- Propiedades implementadas:
  - Property 1: Generador de emails válidos + contraseñas [8,72] → POST /register → 201
  - Property 2: Generador de emails → register × 2 → 409
  - Property 3: Generador de emails inválidos + contraseñas fuera de rango → 422
  - Property 4: Generador de credenciales válidas → register → login → parse JWT → exp-iat=86400
  - Property 5: Generador de usuarios + contraseñas incorrectas → login → 401 sin campo específico
  - Property 6: Generador de contraseñas → register → query DB → bcrypt format
  - Property 7: Generador de requests a /media y /search sin auth → 401
  - Property 8: Generador de respuestas OMDb con N resultados → mapping → len≤10, campos correctos
  - Property 9: Generador de strings vacíos y >100 chars → GET /search → 400
  - Property 10: Generador de queries → GET /search → API Key ausente en respuesta
  - Property 11: Generador de MediaItem válidos → POST /media → status=pendiente, rating=null
  - Property 12: Generador de MediaItems → POST × 2 mismo id_imdb → 409
  - Property 13: Generador de N MediaItems → POST × N → GET /media → exactamente N items
  - Property 14: Generador de MediaItems + status/rating válidos → PATCH → 200 + valor actualizado
  - Property 15: Generador de status inválidos + ratings fuera de rango → PATCH → 422
  - Property 16: Generador de MediaItems → POST → DELETE → 204 → GET/{id} → 404
  - Property 17: Generador de dos usuarios + MediaItem → PATCH/DELETE como usuario B → 403

**Integration tests** con `testcontainers-go`:
- Contra PostgreSQL real para verificar AutoMigrate, constraints y mapeo de errores de BD
- Verificar unique constraint `(user_id, id_imdb)` → HTTP 409
- Verificar error de conexión → HTTP 500

### Frontend (Angular)

**Unit tests** con Jest + Angular Testing Library:
- `SearchBarComponent`: debounce, distinctUntilChanged, cancelación, loading indicator, error display
- `FilterPanelComponent`: opciones por defecto, computed signals, AND logic, mensaje vacío
- `MediaCardComponent`: rendering de campos, "–" para rating null, placeholder de poster
- `AuthService`: almacenamiento de JWT, expiración, interceptor

**Property-based tests** con [`fast-check`](https://github.com/dubzzz/fast-check):
- Cada property test ejecuta mínimo **100 iteraciones**
- Tag de referencia en cada test: `// Feature: movies-series-manager, Property N: <texto de la propiedad>`
- Propiedades implementadas:
  - Property 18: Generador de secuencias de teclas dentro de 400ms → 1 sola petición HTTP
  - Property 19: Generador de listas de MediaItems + combinaciones de filtros → computed() correcto, sin HTTP
  - Property 20: Generador de MediaItems (con/sin rating, con/sin poster) → card renderiza todos los campos

**E2E tests** con Playwright (fuera del alcance inicial):
- Flujo completo: registro → login → búsqueda → agregar → filtrar

