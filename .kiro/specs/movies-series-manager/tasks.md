V2# Implementation Plan: movies-series-manager

> **Nota de arquitectura (actualizada):** este plan describe la implementación original (Go/Angular); el sistema fue reescrito a Rust/Lambda + DynamoDB + Next.js estático — ver `README.md`.

## Overview

Implementación full-stack de la aplicación de gestión de películas y series. El plan sigue un orden incremental: infraestructura y modelos → capa de datos → autenticación → proxy IMDb → CRUD de media → router → frontend modelos/servicios → componentes Angular → tests unitarios → property-based tests → integration tests.

Stack: Go 1.22+ / Gin / GORM / PostgreSQL · Angular 17+ Standalone / Signals / Tailwind CSS · JWT (golang-jwt/jwt/v5) · OMDb API · pgregory.net/rapid (PBT backend) · fast-check (PBT frontend) · testcontainers-go.

---

## Tasks

- [x] 1. Setup del proyecto e infraestructura base
  - [x] 1.1 Inicializar módulo Go y dependencias backend
    - Ejecutar `go mod init` con el nombre de módulo del proyecto
    - Añadir dependencias: `github.com/gin-gonic/gin`, `gorm.io/gorm`, `gorm.io/driver/postgres`, `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto`, `github.com/joho/godotenv`
    - Añadir dependencias de test: `github.com/stretchr/testify`, `pgregory.net/rapid`, `github.com/testcontainers/testcontainers-go`
    - Crear `backend/.env.example` con variables `DB_DSN`, `JWT_SECRET`, `OMDB_API_KEY`, `PORT`
    - _Requirements: 8.1_

  - [x] 1.2 Crear `config/config.go` con carga de variables de entorno
    - Definir struct `Config` con campos `DBDSN`, `JWTSecret`, `OMDbAPIKey`, `Port`
    - Implementar función `Load() (*Config, error)` que lee variables de entorno con `os.Getenv`
    - Retornar error si `DB_DSN` o `JWT_SECRET` están vacíos
    - _Requirements: 8.1_

  - [x] 1.3 Crear `docker-compose.yml` con servicio PostgreSQL
    - Definir servicio `postgres` con imagen `postgres:16-alpine`
    - Exponer puerto 5432, definir variables `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`
    - Añadir volumen persistente para datos
    - _Requirements: 8.1_

  - [x] 1.4 Inicializar proyecto Angular con Angular CLI
    - Crear proyecto con `ng new frontend --standalone --routing --style=css`
    - Instalar Tailwind CSS y configurar `tailwind.config.js` con paleta dark mode (background base `#141414`)
    - Instalar `fast-check` como dependencia de desarrollo
    - Configurar Jest como test runner (reemplazar Karma/Jasmine): instalar `jest`, `@types/jest`, `jest-preset-angular`
    - Crear `jest.config.ts` apuntando a `jest-preset-angular/setup-jest`
    - _Requirements: 7.1_


- [x] 2. Modelos GORM y AutoMigrate
  - [x] 2.1 Implementar `models/user.go`
    - Definir struct `User` embebiendo `gorm.Model`
    - Campos: `Email string` con tags `gorm:"uniqueIndex;not null;size:255"` y `json:"email"`; `Password string` con `gorm:"not null;size:255"` y `json:"-"`
    - _Requirements: 8.1, 8.2_

  - [x] 2.2 Implementar `models/media_item.go`
    - Definir struct `MediaItem` embebiendo `gorm.Model`
    - Campos: `UserID uint`, `ImdbID string` con `uniqueIndex:uq_user_imdb`, `Titulo string`, `Tipo string`, `PosterURL *string`, `Status string` con `default:pendiente`, `Rating *int` con `type:smallint`
    - Añadir tags JSON correspondientes según el diseño (`id_imdb`, `titulo`, `tipo`, `poster_url`, `status`, `rating`, `user_id`)
    - _Requirements: 4.1, 8.2, 8.3_

  - [x] 2.3 Implementar AutoMigrate en `main.go`
    - Abrir conexión GORM con el DSN de `config`
    - Llamar `db.AutoMigrate(&models.User{}, &models.MediaItem{})` al arrancar
    - Retornar error fatal si AutoMigrate falla
    - _Requirements: 8.2_


- [x] 3. Repositorios con interfaces
  - [x] 3.1 Implementar `repositories/user_repo.go`
    - Declarar interfaz `UserRepository` con métodos `Create(user *models.User) error` y `FindByEmail(email string) (*models.User, error)`
    - Implementar struct `userRepository` con campo `db *gorm.DB`
    - `Create`: llamar `db.Create(user)`; mapear error de unique constraint a error tipado `ErrDuplicateEmail`
    - `FindByEmail`: llamar `db.Where("email = ?", email).First(user)`; mapear `gorm.ErrRecordNotFound` a `ErrNotFound`
    - _Requirements: 1.1, 1.2, 8.1, 8.4_

  - [x] 3.2 Implementar `repositories/media_repo.go`
    - Declarar interfaz `MediaRepository` con métodos: `Create`, `FindAllByUserID`, `FindByIDAndUserID`, `Update`, `Delete`
    - Implementar struct `mediaRepository` con campo `db *gorm.DB`
    - `Create`: mapear error de unique constraint a `ErrDuplicateImdb`
    - `FindByIDAndUserID`: retornar `ErrNotFound` si no existe, `ErrForbidden` si `user_id` no coincide
    - `Delete`: soft-delete con `db.Delete(&models.MediaItem{}, "id = ? AND user_id = ?", id, userID)`
    - _Requirements: 4.1, 4.2, 4.4, 4.9, 4.10, 4.11, 8.3, 8.4_


- [x] 4. Auth handlers y JWT middleware
  - [x] 4.1 Implementar `handlers/auth.go` — RegisterHandler
    - Definir structs `RegisterRequest` y `RegisterResponse` según el diseño
    - Bindear JSON con `c.ShouldBindJSON`; retornar 422 si falla la validación
    - Hashear contraseña con `bcrypt.GenerateFromPassword` (cost 12)
    - Llamar `userRepo.Create`; mapear `ErrDuplicateEmail` → 409, error genérico → 500
    - Retornar 201 con `{"email": user.Email}`
    - _Requirements: 1.1, 1.2, 1.3, 1.7_

  - [x] 4.2 Implementar `handlers/auth.go` — LoginHandler
    - Bindear `LoginRequest`; retornar 422 si falla
    - Llamar `userRepo.FindByEmail`; si no existe retornar 401 con `{"error": "invalid credentials"}`
    - Comparar con `bcrypt.CompareHashAndPassword`; si falla retornar 401 con mismo mensaje genérico
    - Generar JWT con `golang-jwt/jwt/v5`: claims `sub`, `email`, `iat`, `exp` (iat + 86400)
    - Firmar con `config.JWTSecret` y retornar 200 con `{"token": signedString}`
    - _Requirements: 1.4, 1.5, 1.6_

  - [x] 4.3 Implementar `middleware/auth.go` — JWT middleware
    - Extraer header `Authorization: Bearer <token>`; retornar 401 si ausente o malformado
    - Parsear y validar JWT con `golang-jwt/jwt/v5` usando `config.JWTSecret`
    - Retornar 401 con `{"error": "token expired"}` si el token expiró
    - Retornar 401 con `{"error": "unauthorized"}` para cualquier otro error de validación
    - Almacenar `userID` y `email` en el contexto Gin con `c.Set`
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_

  - [x] 4.4 Escribir tests unitarios para auth handlers y middleware
    - Usar `testify/mock` para mockear `UserRepository`
    - Cubrir: registro exitoso (201), email duplicado (409), validación fallida (422)
    - Cubrir: login exitoso (200 + JWT), credenciales inválidas (401), usuario no encontrado (401)
    - Cubrir: JWT válido pasa middleware, JWT expirado (401), JWT malformado (401), sin header (401)
    - _Requirements: 1.1–1.7, 2.1–2.5_


- [x] 5. IMDb proxy service
  - [x] 5.1 Implementar `services/imdb_proxy.go`
    - Declarar interfaz `IMDbProxyService` con método `Search(query string) ([]SearchResult, error)`
    - Definir struct `SearchResult` con campos `ImdbID`, `Title`, `Type`, `PosterURL *string` y tags JSON del diseño
    - Implementar `omdbProxyService` que construye la URL de OMDb con `apikey` como query param (nunca expuesta al cliente)
    - Realizar petición HTTP GET con `http.Client` con timeout de 5 segundos
    - Mapear respuesta OMDb: campo `imdbID` → `id_imdb`, `Title` → `titulo`, `Type` → `tipo` (`movie`/`series`), `Poster` → `poster_url` (null si `"N/A"`)
    - Limitar resultados a los primeros 10 (`min(len(results), 10)`)
    - Retornar error tipado `ErrUpstream` si OMDb responde con error o es inalcanzable
    - _Requirements: 3.1, 3.2, 3.3, 3.5, 3.6_

  - [x] 5.2 Implementar `handlers/search.go` — SearchHandler
    - Leer parámetro `q` de la query string
    - Retornar 400 si `q` está vacío, ausente o supera 100 caracteres
    - Llamar `imdbProxy.Search(q)`; mapear `ErrUpstream` → 502, error genérico → 500
    - Retornar 200 con el array JSON de resultados
    - _Requirements: 3.1, 3.4, 3.5_

  - [x] 5.3 Escribir tests unitarios para IMDb proxy service y SearchHandler
    - Usar `httptest.NewServer` para simular respuestas de OMDb
    - Cubrir: mapeo correcto de campos, límite de 10 resultados, `poster_url` null cuando `"N/A"`
    - Cubrir: query vacía (400), query >100 chars (400), OMDb error (502)
    - Verificar que la API Key no aparece en ninguna respuesta del handler
    - _Requirements: 3.1–3.6_


- [x] 6. Media handlers (CRUD completo)
  - [x] 6.1 Implementar `handlers/media.go` — CreateMediaHandler
    - Definir struct `CreateMediaRequest` con campos y validaciones del diseño (`binding:"required"`, `oneof=movie series`)
    - Extraer `userID` del contexto Gin (puesto por el middleware JWT)
    - Construir `models.MediaItem` con `Status: "pendiente"` y `Rating: nil`
    - Llamar `mediaRepo.Create`; mapear `ErrDuplicateImdb` → 409, error genérico → 500
    - Retornar 201 con el MediaItem creado
    - _Requirements: 4.1, 4.2, 4.3_

  - [x] 6.2 Implementar `handlers/media.go` — ListMediaHandler
    - Extraer `userID` del contexto Gin
    - Llamar `mediaRepo.FindAllByUserID(userID)`; retornar 500 en error de BD
    - Retornar 200 con array JSON (array vacío `[]` si no hay items, nunca `null`)
    - _Requirements: 4.4_

  - [x] 6.3 Implementar `handlers/media.go` — PatchMediaHandler
    - Definir struct `PatchMediaRequest` con `Status *string` y `Rating *int` (ambos `omitempty`)
    - Parsear `:id` de la ruta como `uint`; retornar 400 si no es numérico
    - Llamar `mediaRepo.FindByIDAndUserID`; mapear `ErrNotFound` → 404, `ErrForbidden` → 403
    - Validar manualmente: si `Status` presente, debe ser `pendiente` o `visto` (422 si no); si `Rating` presente, debe estar en [1,5] (422 si no)
    - Actualizar campos en el item y llamar `mediaRepo.Update`; retornar 200 con item actualizado
    - _Requirements: 4.5, 4.6, 4.7, 4.8, 4.10, 4.11_

  - [x] 6.4 Implementar `handlers/media.go` — DeleteMediaHandler
    - Parsear `:id`; llamar `mediaRepo.FindByIDAndUserID` para verificar existencia y ownership
    - Mapear `ErrNotFound` → 404, `ErrForbidden` → 403
    - Llamar `mediaRepo.Delete(id, userID)`; retornar 204 sin cuerpo
    - _Requirements: 4.9, 4.10, 4.11_

  - [x] 6.5 Escribir tests unitarios para media handlers
    - Usar `testify/mock` para mockear `MediaRepository`
    - Cubrir: crear item (201), id_imdb duplicado (409), campos inválidos (422)
    - Cubrir: listar items (200), lista vacía (200 con `[]`)
    - Cubrir: PATCH status válido (200), PATCH rating válido (200), status inválido (422), rating fuera de rango (422)
    - Cubrir: DELETE exitoso (204), item no encontrado (404), item de otro usuario (403)
    - _Requirements: 4.1–4.11_


- [x] 7. Router Gin con grupos de rutas
  - [x] 7.1 Implementar `router/router.go`
    - Crear función `SetupRouter(cfg *config.Config, db *gorm.DB) *gin.Engine`
    - Instanciar repositorios y servicios con inyección de dependencias
    - Grupo público (sin middleware): `POST /register`, `POST /login`
    - Grupo protegido con `middleware.AuthMiddleware(cfg.JWTSecret)`: `GET /search`, `GET /media`, `POST /media`, `PATCH /media/:id`, `DELETE /media/:id`
    - Registrar middleware global de recuperación de panics (`gin.Recovery()`)
    - _Requirements: 2.1, 2.2_

  - [x] 7.2 Completar `main.go` con arranque del servidor
    - Cargar config, conectar BD, ejecutar AutoMigrate, llamar `router.SetupRouter`, iniciar `http.ListenAndServe` en el puerto configurado
    - _Requirements: 8.1, 8.2_

- [x] 8. Checkpoint — Backend compilable y rutas registradas
  - Ejecutar `go build ./...` sin errores de compilación
  - Ejecutar `go vet ./...` sin advertencias
  - Asegurar que todos los tests unitarios existentes pasan con `go test ./... -count=1`
  - Preguntar al usuario si hay dudas antes de continuar con el frontend.


- [x] 9. Modelos TypeScript y servicios Angular
  - [x] 9.1 Crear `shared/models/user.model.ts` y `shared/models/media-item.model.ts`
    - Definir interfaces `User`, `MediaItem`, `SearchResult`, `FilterTipo`, `FilterStatus` exactamente como en el diseño
    - Exportar todos los tipos desde un barrel `shared/models/index.ts`
    - _Requirements: 4.1, 6.1, 6.2_

  - [x] 9.2 Implementar `core/services/auth.service.ts`
    - Métodos: `register(email, password): Observable<{email: string}>`, `login(email, password): Observable<{token: string}>`, `logout(): void`, `getToken(): string | null`, `isAuthenticated(): boolean`
    - Almacenar JWT en `localStorage` bajo la clave `auth_token`
    - Exponer `currentUser` como `Signal<{email: string} | null>` derivado del token almacenado
    - _Requirements: 1.4, 2.1_

  - [x] 9.3 Implementar `core/services/media.service.ts`
    - Métodos: `getAll(): Observable<MediaItem[]>`, `create(item: CreateMediaRequest): Observable<MediaItem>`, `patch(id: number, data: PatchMediaRequest): Observable<MediaItem>`, `delete(id: number): Observable<void>`, `search(query: string): Observable<SearchResult[]>`
    - Usar `HttpClient` con rutas relativas (configurar `baseUrl` en `environment.ts`)
    - _Requirements: 3.1, 4.1, 4.4, 4.5, 4.7, 4.9_

  - [x] 9.4 Implementar `core/interceptors/auth.interceptor.ts`
    - Interceptor funcional (`HttpInterceptorFn`) que añade `Authorization: Bearer <token>` a todas las peticiones si hay token en `AuthService`
    - Si la respuesta es 401, llamar `authService.logout()` y redirigir a `/login`
    - Registrar en `app.config.ts` con `provideHttpClient(withInterceptors([authInterceptor]))`
    - _Requirements: 2.1, 2.2_

  - [x] 9.5 Implementar `core/guards/auth.guard.ts`
    - Guard funcional (`CanActivateFn`) que verifica `authService.isAuthenticated()`
    - Redirigir a `/login` si no autenticado
    - Configurar en el router de Angular para proteger la ruta `/media`
    - _Requirements: 2.1_


- [x] 10. Componentes Angular — Auth
  - [x] 10.1 Implementar `features/auth/login/login.component.ts`
    - Componente standalone con `ReactiveFormsModule`
    - Formulario con campos `email` (validators: `required`, `email`) y `password` (`required`)
    - Al submit: llamar `authService.login()`, navegar a `/media` en éxito, mostrar mensaje de error en fallo
    - Template con clases Tailwind dark mode; fondo `bg-[#141414]`
    - _Requirements: 1.4, 7.1_

  - [x] 10.2 Implementar `features/auth/register/register.component.ts`
    - Componente standalone con `ReactiveFormsModule`
    - Formulario con `email` y `password` (validators: `required`, `minLength(8)`, `maxLength(72)`)
    - Al submit: llamar `authService.register()`, navegar a `/login` en éxito, mostrar error en fallo (409 → "Email ya registrado", 422 → mensaje del servidor)
    - _Requirements: 1.1, 1.3, 7.1_


- [x] 11. Componentes Angular — Media
  - [x] 11.1 Implementar `features/media/search-bar/search-bar.component.ts`
    - Componente standalone con `ReactiveFormsModule` y `CommonModule`
    - `FormControl` con pipeline RxJS: `debounceTime(400)`, `distinctUntilChanged()`, `filter(q => q.length >= 2)`, `switchMap` hacia `mediaService.search()`
    - Signals: `results = signal<SearchResult[]>([])`, `isLoading = signal(false)`, `error = signal<string | null>(null)`
    - Limpiar resultados y cancelar petición cuando el valor se borra (longitud < 2)
    - Mostrar spinner mientras `isLoading()` es true; mostrar mensaje de error si `error()` no es null
    - Emitir evento `(addItem)` al hacer clic en un resultado para que el padre llame a `mediaService.create()`
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

  - [x] 11.2 Implementar `features/media/filter-panel/filter-panel.component.ts`
    - Componente standalone que expone outputs `filterTipoChange` y `filterStatusChange` (o usa signals de entrada/salida con `model()`)
    - Opciones tipo: Todos / Películas / Series; opciones status: Todos / Pendientes / Vistos
    - Valor por defecto `'todos'` en ambos filtros al inicializar
    - _Requirements: 6.1, 6.2, 6.3_

  - [x] 11.3 Implementar `features/media/media-card/media-card.component.ts`
    - Componente standalone con `@Input() item: MediaItem`
    - Mostrar: imagen `poster_url` (con `(error)` handler que carga placeholder bundled), `titulo`, `tipo`, `status`, `rating` (mostrar `"–"` si `null`)
    - Emitir eventos `(statusChange)` y `(ratingChange)` para que el padre llame a `mediaService.patch()`
    - Emitir evento `(deleteItem)` para que el padre llame a `mediaService.delete()`
    - Aplicar clases Tailwind dark mode; card con `bg-[#1f1f1f]` o similar
    - _Requirements: 7.2, 7.3_

  - [x] 11.4 Implementar `features/media/media-list/media-list.component.ts`
    - Componente standalone principal; inyectar `MediaService`
    - Signals: `allItems = signal<MediaItem[]>([])`, `filterTipo = signal<FilterTipo>('todos')`, `filterStatus = signal<FilterStatus>('todos')`
    - `filteredItems = computed(...)` aplicando AND logic según el diseño
    - Cargar items con `mediaService.getAll()` en `ngOnInit` y actualizar `allItems`
    - Integrar `SearchBarComponent`, `FilterPanelComponent` y `MediaCardComponent`
    - Mostrar mensaje "No hay items que coincidan con los filtros" cuando `filteredItems().length === 0`
    - Layout responsive con Tailwind: 1 columna en ≤640px, 2–3 columnas en 641–1024px, ≥4 columnas en >1024px
    - _Requirements: 6.3, 6.4, 6.5, 6.6, 6.7, 7.4, 7.5_

- [x] 12. Checkpoint — Frontend compilable y navegación funcional
  - Ejecutar `ng build` sin errores de compilación TypeScript
  - Ejecutar `npx jest --testPathPattern="auth|media-list|media-card|filter-panel|search-bar" --passWithNoTests` para verificar que los tests existentes pasan
  - Preguntar al usuario si hay dudas antes de continuar con los tests.


- [x] 13. Property-based tests backend — Properties 1–9 (rapid)
  - [x] 13.1 Escribir property test para Property 1: Registro con datos válidos siempre crea usuario
    - **Property 1: Registro con datos válidos siempre crea usuario**
    - Generador: emails con formato válido (rapid.StringMatching) + contraseñas de longitud [8, 72]
    - Verificar: POST `/register` → HTTP 201 con `email` en el cuerpo
    - Tag: `// Feature: movies-series-manager, Property 1: Registro con datos válidos siempre crea usuario`
    - Mínimo 100 iteraciones con `rapid.Check`
    - **Validates: Requirements 1.1**

  - [x] 13.2 Escribir property test para Property 2: Email duplicado siempre retorna 409
    - **Property 2: Email duplicado siempre retorna 409**
    - Generador: email válido → registrar → intentar registrar de nuevo con contraseña distinta
    - Verificar: segundo POST `/register` → HTTP 409
    - Tag: `// Feature: movies-series-manager, Property 2: Email duplicado siempre retorna 409`
    - **Validates: Requirements 1.2**

  - [x] 13.3 Escribir property test para Property 3: Validación de campos rechaza entradas inválidas
    - **Property 3: Validación de campos de registro rechaza entradas inválidas**
    - Generador: emails malformados (sin `@`, con espacios) OR contraseñas de longitud <8 o >72
    - Verificar: POST `/register` → HTTP 422
    - Tag: `// Feature: movies-series-manager, Property 3: Validación de campos de registro rechaza entradas inválidas`
    - **Validates: Requirements 1.3**

  - [x] 13.4 Escribir property test para Property 4: Round-trip registro → login produce JWT con exp-iat=86400
    - **Property 4: Round-trip registro → login produce JWT con expiración de 24 horas**
    - Generador: par (email válido, contraseña válida) → register → login → parsear JWT sin verificar firma
    - Verificar: `exp - iat == 86400` exactos
    - Tag: `// Feature: movies-series-manager, Property 4: Round-trip registro → login produce JWT con expiración de 24 horas`
    - **Validates: Requirements 1.4, 1.5**

  - [x] 13.5 Escribir property test para Property 5: Credenciales inválidas retornan 401 sin revelar campo
    - **Property 5: Credenciales inválidas siempre retornan 401 sin revelar el campo incorrecto**
    - Generador: usuario registrado + contraseña incorrecta aleatoria
    - Verificar: POST `/login` → HTTP 401; cuerpo de respuesta no contiene "email" ni "password" como campo específico
    - Tag: `// Feature: movies-series-manager, Property 5: Credenciales inválidas siempre retornan 401 sin revelar el campo incorrecto`
    - **Validates: Requirements 1.6**

  - [x] 13.6 Escribir property test para Property 6: Contraseñas almacenadas como bcrypt hashes
    - **Property 6: Las contraseñas se almacenan siempre como bcrypt hashes**
    - Generador: contraseña válida → register → consultar BD directamente
    - Verificar: valor almacenado comienza con `$2a$` o `$2b$` y no es igual al texto plano
    - Tag: `// Feature: movies-series-manager, Property 6: Las contraseñas se almacenan siempre como bcrypt hashes`
    - **Validates: Requirements 1.7**

  - [x] 13.7 Escribir property test para Property 7: Endpoints protegidos rechazan requests sin JWT válido
    - **Property 7: Endpoints protegidos rechazan requests sin JWT válido**
    - Generador: método HTTP (GET/POST/PATCH/DELETE) + ruta bajo `/media` o `/search` + cuerpo aleatorio
    - Verificar: sin header `Authorization` → HTTP 401; con token malformado → HTTP 401
    - Tag: `// Feature: movies-series-manager, Property 7: Endpoints protegidos rechazan requests sin JWT válido`
    - **Validates: Requirements 2.1, 2.4, 2.5**

  - [x] 13.8 Escribir property test para Property 8: El proxy mapea resultados correctamente y limita a 10
    - **Property 8: El proxy mapea resultados correctamente y limita a 10**
    - Generador: respuesta OMDb simulada con N resultados (N en [0, 50])
    - Verificar: array resultante tiene longitud `min(N, 10)`; cada elemento tiene `id_imdb`, `titulo`, `tipo` en `{movie, series}`, `poster_url` (string o null)
    - Tag: `// Feature: movies-series-manager, Property 8: El proxy mapea resultados correctamente y limita a 10`
    - **Validates: Requirements 3.2, 3.3**

  - [x] 13.9 Escribir property test para Property 9: Queries inválidas al proxy retornan 400
    - **Property 9: Queries inválidas al proxy siempre retornan 400**
    - Generador: strings de longitud 0 o >100 caracteres, o parámetro `q` ausente
    - Verificar: GET `/search` → HTTP 400
    - Tag: `// Feature: movies-series-manager, Property 9: Queries inválidas al proxy siempre retornan 400`
    - **Validates: Requirements 3.4**


- [x] 14. Property-based tests backend — Properties 10–17 (rapid)
  - [x] 14.1 Escribir property test para Property 10: La API Key nunca aparece en ninguna respuesta del proxy
    - **Property 10: La API Key nunca aparece en ninguna respuesta del proxy**
    - Generador: queries válidas e inválidas → GET `/search`
    - Verificar: en headers y cuerpo de la respuesta no aparece el valor de `OMDB_API_KEY`
    - Tag: `// Feature: movies-series-manager, Property 10: La API Key nunca aparece en ninguna respuesta del proxy`
    - **Validates: Requirements 3.6**

  - [x] 14.2 Escribir property test para Property 11: Crear MediaItem produce status=pendiente y rating=null
    - **Property 11: Crear MediaItem siempre produce status=pendiente y rating=null**
    - Generador: combinaciones válidas de `{id_imdb, titulo, tipo, poster_url}`
    - Verificar: POST `/media` → HTTP 201; cuerpo contiene `status == "pendiente"` y `rating == null`
    - Tag: `// Feature: movies-series-manager, Property 11: Crear MediaItem siempre produce status=pendiente y rating=null`
    - **Validates: Requirements 4.1**

  - [x] 14.3 Escribir property test para Property 12: id_imdb duplicado para el mismo usuario retorna 409
    - **Property 12: id_imdb duplicado para el mismo usuario siempre retorna 409**
    - Generador: MediaItem válido → POST × 2 con mismo `id_imdb` para el mismo usuario
    - Verificar: segundo POST → HTTP 409
    - Tag: `// Feature: movies-series-manager, Property 12: id_imdb duplicado para el mismo usuario siempre retorna 409`
    - **Validates: Requirements 4.2, 8.3**

  - [x] 14.4 Escribir property test para Property 13: Round-trip crear → listar preserva todos los MediaItems
    - **Property 13: Round-trip crear → listar preserva todos los MediaItems del usuario**
    - Generador: conjunto de N MediaItems válidos con `id_imdb` únicos (N en [1, 10])
    - Verificar: POST × N → GET `/media` → array de exactamente N items con campos originales intactos
    - Tag: `// Feature: movies-series-manager, Property 13: Round-trip crear → listar preserva todos los MediaItems del usuario`
    - **Validates: Requirements 4.4**

  - [x] 14.5 Escribir property test para Property 14: PATCH con valores válidos actualiza el campo y retorna 200
    - **Property 14: PATCH con valores válidos actualiza el campo y retorna 200**
    - Generador: MediaItem existente + `status` en `{pendiente, visto}` OR `rating` en `{1,2,3,4,5}`
    - Verificar: PATCH `/media/:id` → HTTP 200; cuerpo refleja el nuevo valor
    - Tag: `// Feature: movies-series-manager, Property 14: PATCH con valores válidos actualiza el campo y retorna 200`
    - **Validates: Requirements 4.5, 4.7**

  - [x] 14.6 Escribir property test para Property 15: PATCH con valores inválidos siempre retorna 422
    - **Property 15: PATCH con valores inválidos siempre retorna 422**
    - Generador: `status` que no sea `pendiente` ni `visto`, OR `rating` fuera de [1, 5]
    - Verificar: PATCH `/media/:id` → HTTP 422
    - Tag: `// Feature: movies-series-manager, Property 15: PATCH con valores inválidos siempre retorna 422`
    - **Validates: Requirements 4.6, 4.8**

  - [x] 14.7 Escribir property test para Property 16: Round-trip crear → eliminar → verificar ausencia
    - **Property 16: Round-trip crear → eliminar → verificar ausencia**
    - Generador: MediaItem válido → POST → DELETE → GET `/:id`
    - Verificar: DELETE → HTTP 204; GET posterior → HTTP 404
    - Tag: `// Feature: movies-series-manager, Property 16: Round-trip crear → eliminar → verificar ausencia`
    - **Validates: Requirements 4.9, 4.10**

  - [x] 14.8 Escribir property test para Property 17: Acceso a MediaItem de otro usuario retorna 403
    - **Property 17: Acceso a MediaItem de otro usuario siempre retorna 403**
    - Generador: dos usuarios distintos; usuario A crea un MediaItem; usuario B intenta PATCH o DELETE sobre ese item
    - Verificar: petición de usuario B → HTTP 403
    - Tag: `// Feature: movies-series-manager, Property 17: Acceso a MediaItem de otro usuario siempre retorna 403`
    - **Validates: Requirements 4.11**


- [x] 15. Integration tests backend con testcontainers-go
  - [x] 15.1 Escribir integration tests con PostgreSQL real (testcontainers-go)
    - Levantar contenedor PostgreSQL con `testcontainers-go` en `TestMain`
    - Ejecutar AutoMigrate contra el contenedor y verificar que las tablas `users` y `media_items` existen con las columnas correctas
    - Verificar unique constraint `(user_id, id_imdb)`: insertar dos MediaItems con mismo `id_imdb` para el mismo usuario → error de BD mapeado a HTTP 409
    - Verificar error de conexión a BD → HTTP 500 con log server-side
    - _Requirements: 8.2, 8.3, 8.4_

- [x] 16. Property-based tests frontend — Properties 18–20 (fast-check)
  - [x] 16.1 Escribir property test para Property 18: El debounce garantiza como máximo una petición por ráfaga de teclas
    - **Property 18: El debounce garantiza como máximo una petición por ráfaga de teclas**
    - Generador (fast-check): secuencia de N strings (N en [2, 20]) con intervalos <400ms entre ellos
    - Usar `fakeAsync` + `tick` de Angular Testing para simular el tiempo
    - Mockear `MediaService.search` con `jest.fn()` y contar llamadas
    - Verificar: exactamente 1 llamada HTTP al endpoint `/search` por ráfaga
    - Tag: `// Feature: movies-series-manager, Property 18: El debounce garantiza como máximo una petición por ráfaga de teclas`
    - Mínimo 100 iteraciones con `fc.assert(fc.property(...))`
    - **Validates: Requirements 5.1, 5.2**

  - [x] 16.2 Escribir property test para Property 19: El filtrado local es correcto y no genera peticiones HTTP
    - **Property 19: El filtrado local es correcto y no genera peticiones HTTP**
    - Generador (fast-check): lista de MediaItems con `tipo` y `status` aleatorios + combinación de filtros `(filterTipo, filterStatus)`
    - Instanciar `MediaListComponent` en TestBed con `MediaService` mockeado
    - Establecer `allItems` y filtros; leer `filteredItems()`
    - Verificar: resultado contiene exactamente los items que satisfacen ambas condiciones (AND); `MediaService.getAll` no se llama adicional al inicial
    - Tag: `// Feature: movies-series-manager, Property 19: El filtrado local es correcto y no genera peticiones HTTP`
    - **Validates: Requirements 6.3, 6.4, 6.5, 6.6**

  - [x] 16.3 Escribir property test para Property 20: Las cards renderizan todos los campos de un MediaItem
    - **Property 20: Las cards renderizan todos los campos de un MediaItem**
    - Generador (fast-check): MediaItems con `rating` null o en [1,5] y `poster_url` null o string válido
    - Renderizar `MediaCardComponent` con `TestBed.createComponent`
    - Verificar: `titulo`, `tipo`, `status` presentes en el DOM; cuando `rating == null` el texto `"–"` está presente; cuando `poster_url == null` el placeholder está en el DOM
    - Tag: `// Feature: movies-series-manager, Property 20: Las cards renderizan todos los campos de un MediaItem`
    - **Validates: Requirements 7.2**

- [x] 17. Checkpoint final — Todos los tests pasan
  - Ejecutar `go test ./... -count=1 -race` en el backend y verificar que todos los tests (unitarios, PBT, integration) pasan sin race conditions
  - Ejecutar `npx jest --run` en el frontend y verificar que todos los tests (unitarios y PBT) pasan
  - Ejecutar `ng build --configuration production` y verificar que el bundle se genera sin errores
  - Preguntar al usuario si hay dudas antes de dar la feature por completada.


---

## Notes

- Las tareas marcadas con `*` son opcionales y pueden omitirse para un MVP más rápido; sin embargo, cubren las 20 propiedades de corrección definidas en el diseño.
- Cada tarea referencia los requisitos específicos para trazabilidad completa.
- Los checkpoints (tareas 8, 12, 17) garantizan validación incremental antes de avanzar a la siguiente fase.
- Los property tests de backend usan `pgregory.net/rapid` con mínimo 100 iteraciones cada uno.
- Los property tests de frontend usan `fast-check` con mínimo 100 iteraciones cada uno.
- Los integration tests de backend usan `testcontainers-go` contra PostgreSQL real.
- Todos los tests PBT deben incluir el tag `// Feature: movies-series-manager, Property N: <texto>` para trazabilidad.
- El orden de las waves en el grafo de dependencias garantiza que no se escriben dos tareas al mismo archivo simultáneamente.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2", "1.3", "1.4"] },
    { "id": 1, "tasks": ["2.1", "2.2"] },
    { "id": 2, "tasks": ["2.3", "3.1", "3.2"] },
    { "id": 3, "tasks": ["4.1", "4.2", "4.3"] },
    { "id": 4, "tasks": ["5.1", "6.1", "6.2"] },
    { "id": 5, "tasks": ["5.2", "6.3", "6.4"] },
    { "id": 6, "tasks": ["4.4", "5.3", "6.5", "7.1"] },
    { "id": 7, "tasks": ["7.2"] },
    { "id": 8, "tasks": ["9.1", "9.2"] },
    { "id": 9, "tasks": ["9.3", "9.4", "9.5"] },
    { "id": 10, "tasks": ["10.1", "10.2"] },
    { "id": 11, "tasks": ["11.1", "11.2", "11.3"] },
    { "id": 12, "tasks": ["11.4"] },
    { "id": 13, "tasks": ["13.1", "13.2", "13.3", "13.7", "13.8", "13.9"] },
    { "id": 14, "tasks": ["13.4", "13.5", "13.6", "14.1", "14.2", "14.3"] },
    { "id": 15, "tasks": ["14.4", "14.5", "14.6", "14.7", "14.8"] },
    { "id": 16, "tasks": ["15.1", "16.1", "16.2", "16.3"] }
  ]
}
```
