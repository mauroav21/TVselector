# Requirements Document

> **Nota de arquitectura (actualizada):** stack reescrito a Rust/Lambda + DynamoDB + Next.js estático (S3/CloudFront) con TMDB en vez de OMDb — ver `README.md`. Los requisitos de producto de más abajo siguen vigentes.

## Introduction

Web application para que dos usuarios (una pareja) gestionen conjuntamente su lista de películas y series. Permite buscar títulos a través de un proxy hacia la API de IMDb, agregarlos a una lista compartida, marcarlos como vistos o pendientes, y asignarles una valoración personal. El sistema expone una API REST en Go (Gin + GORM) con autenticación JWT y una SPA en Angular 17+ con diseño Dark Mode estilo Netflix.

## Glossary

- **System**: El sistema completo (backend + frontend).
- **API**: El servidor backend construido con Go/Gin.
- **Client**: La aplicación frontend construida con Angular 17+.
- **User**: Persona registrada en el sistema (uno de los dos miembros de la pareja).
- **MediaItem**: Entidad que representa una película o serie en la lista del usuario, con campos: id_imdb, título, tipo, poster_url, status, rating, user_id.
- **IMDb_Proxy**: Endpoint del backend que actúa como intermediario hacia la API externa de IMDb, ocultando la API Key.
- **JWT**: JSON Web Token usado para autenticar las peticiones del Client hacia la API.
- **Status**: Estado de un MediaItem: `pendiente` o `visto`.
- **Rating**: Valoración numérica de un MediaItem en escala 1–5.
- **SearchBar**: Componente Angular que gestiona la búsqueda de títulos con debounce.
- **FilterPanel**: Componente Angular que aplica filtros locales sobre la lista cargada.

---

## Requirements

### Requirement 1: Registro e inicio de sesión de usuarios

**User Story:** As a User, I want to register and log in with my credentials, so that I can access my personal media list securely.

#### Acceptance Criteria

1. WHEN a User submits a registration form with a unique email (valid format) and a password between 8 and 72 characters, THE API SHALL create a new User record and return HTTP 201 with a response body containing the created user's email.
2. IF a User submits a registration form with an email that already exists, THEN THE API SHALL return HTTP 409 with an error message indicating the email is already registered.
3. IF a User submits a registration form with a malformed email or a password outside the 8–72 character range, THEN THE API SHALL return HTTP 422 with a descriptive error message identifying the invalid field.
4. WHEN a User submits valid credentials on the login endpoint, THE API SHALL return HTTP 200 with a response body containing a signed JWT.
5. WHILE the JWT returned on login is valid, it SHALL have an expiration of exactly 24 hours from the time of issuance.
6. IF a User submits invalid credentials on the login endpoint, THEN THE API SHALL return HTTP 401 with an error message indicating the credentials are invalid, without specifying which field is incorrect.
7. THE API SHALL store passwords as bcrypt hashes and SHALL NOT store plaintext passwords.

---

### Requirement 2: Protección de rutas mediante JWT

**User Story:** As a User, I want my media list to be protected, so that only authenticated users can read or modify it.

#### Acceptance Criteria

1. IF a request to any protected endpoint (all routes under `/media` and `/search`) does not include an `Authorization: Bearer <token>` header with a valid JWT, THEN THE API SHALL return HTTP 401.
2. IF a request carries a valid, non-expired JWT in the `Authorization: Bearer <token>` header, THEN THE API SHALL proceed to the route handler and return the resource response.
3. IF a JWT has expired, THEN THE API SHALL return HTTP 401 with a message indicating token expiration.
4. THE API SHALL validate the JWT signature using the server-side secret key on every request to a protected endpoint.
5. IF the `Authorization` header is present but the token is malformed or cannot be parsed as a JWT, THEN THE API SHALL return HTTP 401.

---

### Requirement 3: Búsqueda de títulos a través del proxy IMDb

**User Story:** As a User, I want to search for movies and series by title, so that I can find content to add to my list without exposing the IMDb API Key.

#### Acceptance Criteria

1. WHEN an authenticated User sends GET `/search?q={query}` with a query string between 1 and 100 characters, THE IMDb_Proxy SHALL forward the request to the IMDb API using the server-side API Key and return the results as a JSON array.
2. WHEN the IMDb API returns results, THE IMDb_Proxy SHALL map each result to an object containing: id_imdb, título, tipo (movie/series), and poster_url; IF poster_url is not available, THE IMDb_Proxy SHALL set it to null.
3. WHEN the IMDb API returns results, THE IMDb_Proxy SHALL return at most 10 results per query.
4. IF the query string `q` is empty, absent, or exceeds 100 characters, THEN THE IMDb_Proxy SHALL return HTTP 400 with a descriptive error message.
5. IF the IMDb API returns an error or is unreachable, THEN THE IMDb_Proxy SHALL return HTTP 502 with a descriptive error message.
6. THE IMDb_Proxy SHALL NOT expose the IMDb API Key in any response header or body.

---

### Requirement 4: Gestión de la lista de MediaItems

**User Story:** As a User, I want to add, view, update, and remove movies and series from my list, so that I can keep track of what I want to watch and what I have already seen.

#### Acceptance Criteria

1. WHEN an authenticated User sends POST `/media` with a valid id_imdb (non-empty string), título (non-empty string), tipo (`movie` or `series`), and poster_url (string or null), THE API SHALL create a MediaItem associated to that User with status `pendiente` and rating null, and return HTTP 201 with the created MediaItem in the response body.
2. IF an authenticated User sends POST `/media` with an id_imdb that already exists in that User's list, THEN THE API SHALL return HTTP 409 with an error message indicating the item is already in the list.
3. IF an authenticated User sends POST `/media` with any required field missing or invalid, THEN THE API SHALL return HTTP 422 with an error message identifying the invalid field.
4. WHEN an authenticated User sends GET `/media`, THE API SHALL return HTTP 200 with a JSON array of all MediaItems belonging to that User.
5. WHEN an authenticated User sends PATCH `/media/{id}` with a valid status value (`pendiente` or `visto`), THE API SHALL update the MediaItem status and return HTTP 200 with the updated MediaItem.
6. IF an authenticated User sends PATCH `/media/{id}` with an invalid status value (not `pendiente` or `visto`), THEN THE API SHALL return HTTP 422 with a descriptive error message.
7. WHEN an authenticated User sends PATCH `/media/{id}` with a rating value between 1 and 5 inclusive (integer), THE API SHALL update the MediaItem rating and return HTTP 200 with the updated MediaItem.
8. IF an authenticated User sends PATCH `/media/{id}` with a rating value outside the range 1–5, THEN THE API SHALL return HTTP 422 with a descriptive error message.
9. WHEN an authenticated User sends DELETE `/media/{id}`, THE API SHALL remove the MediaItem from that User's list and return HTTP 204 with no response body.
10. IF an authenticated User sends any request to `/media/{id}` for a MediaItem that does not exist, THEN THE API SHALL return HTTP 404.
11. IF an authenticated User sends any request to `/media/{id}` for a MediaItem that belongs to a different User, THEN THE API SHALL return HTTP 403.

---

### Requirement 5: Búsqueda automática con debounce en el Client

**User Story:** As a User, I want the search results to appear automatically as I type, so that I don't have to press a button to search.

#### Acceptance Criteria

1. WHEN a User types in the SearchBar and the query is at least 2 characters, THE Client SHALL wait 400 milliseconds after the last keystroke before sending a request to GET `/search?q=`.
2. IF the query value has not changed since the last search request was sent, THEN THE Client SHALL NOT send a new request.
3. WHEN the SearchBar value is cleared, THE Client SHALL cancel any pending search request, display an empty results list, and clear any previously displayed error message.
4. WHILE a search request is in progress, THE Client SHALL display a loading indicator to the User.
5. IF the search request returns an error, THE Client SHALL display an error message indicating the nature of the failure.

---

### Requirement 6: Filtros locales sobre la lista de MediaItems

**User Story:** As a User, I want to filter my media list by type and status, so that I can quickly find what I'm looking for without reloading data from the server.

#### Acceptance Criteria

1. THE FilterPanel SHALL provide a filter by tipo with options: Todos, Películas, Series; the default selection SHALL be Todos on first render.
2. THE FilterPanel SHALL provide a filter by status with options: Todos, Pendientes, Vistos; the default selection SHALL be Todos on first render.
3. WHEN a User selects a filter option, THE Client SHALL recompute the filtered list using Angular `computed()` signals without making a new HTTP request.
4. WHEN both the tipo filter and the status filter are set to a value other than Todos simultaneously, THE Client SHALL apply both filters conjunctively (AND logic).
5. WHEN both filters are set to Todos, THE Client SHALL display all MediaItems in the User's list.
6. WHEN a User resets a filter to Todos, THE Client SHALL recompute the filtered list to include all items matching the remaining active filter.
7. WHEN the filtered list is empty, THE Client SHALL display a message indicating no items match the current filters.

---

### Requirement 7: Diseño Dark Mode estilo Netflix

**User Story:** As a User, I want the application to have a dark, visually appealing interface, so that browsing my media list is comfortable and enjoyable.

#### Acceptance Criteria

1. THE Client SHALL apply a dark color palette as the default theme using Tailwind CSS utility classes, with a background no lighter than `#141414`.
2. THE Client SHALL display each MediaItem as a card showing: poster_url image, título, tipo, status, and rating; IF rating is null or unset, THE Client SHALL display "–" in place of the rating value.
3. WHEN a poster_url image fails to load, THE Client SHALL display a default placeholder image that is bundled with the application.
4. THE Client SHALL be responsive: on viewport widths ≤ 640px the layout SHALL use a single-column grid; on widths 641–1024px it SHALL use 2–3 columns; on widths > 1024px it SHALL use 4 or more columns.
5. THE Client SHALL display a grid of MediaItem cards that adapts its column count according to the breakpoints defined in criterion 4.

---

### Requirement 8: Persistencia de datos en PostgreSQL

**User Story:** As a User, I want my media list to be persisted in a database, so that my data is not lost between sessions.

#### Acceptance Criteria

1. THE API SHALL use GORM to manage all database interactions with PostgreSQL.
2. WHEN the API starts, THE API SHALL run GORM AutoMigrate to ensure the `users` and `media_items` tables exist with all columns, data types, and constraints defined in the data model (including the unique constraint on (user_id, id_imdb)).
3. THE API SHALL enforce a unique constraint on (user_id, id_imdb) in the `media_items` table; IF a duplicate insert is attempted, THE API SHALL return HTTP 409.
4. IF a database infrastructure operation fails (connection error, query timeout, etc.), THEN THE API SHALL return HTTP 500 and record the error cause server-side.
