use axum::{
    extract::{Path, State},
    http::StatusCode,
    Extension, Json,
};
use domain::media::{CreateMediaRequest, MediaItem, PatchMediaRequest};
use domain::AppError;

use crate::{middleware::auth_layer::AuthUser, state::AppState};

/// Feature: movies-series-manager, Property 13: always returns exactly the
/// authenticated user's items, `[]` rather than null when empty.
pub async fn list(
    State(state): State<AppState>,
    Extension(user): Extension<AuthUser>,
) -> Result<Json<Vec<MediaItem>>, AppError> {
    let items = state.media_repo.list_by_user(&user.user_id).await?;
    Ok(Json(items))
}

/// Feature: movies-series-manager, Property 11 & 12: created with
/// status=pendiente/rating=null; duplicate id_imdb for this user -> 409.
pub async fn create(
    State(state): State<AppState>,
    Extension(user): Extension<AuthUser>,
    Json(req): Json<CreateMediaRequest>,
) -> Result<(StatusCode, Json<MediaItem>), AppError> {
    req.validate()?;
    let item = state
        .media_repo
        .create(
            &user.user_id,
            &req.id_imdb,
            &req.titulo,
            &req.tipo,
            req.poster_url.as_deref(),
        )
        .await?;
    Ok((StatusCode::CREATED, Json(item)))
}

/// Feature: movies-series-manager, Property 14, 15 & 17: valid patch -> 200
/// updated item; invalid values -> 422; not found -> 404; wrong owner -> 403
/// (ownership is checked, via find_by_id_for_user, before any mutation).
pub async fn patch_item(
    State(state): State<AppState>,
    Extension(user): Extension<AuthUser>,
    Path(id): Path<String>,
    Json(req): Json<PatchMediaRequest>,
) -> Result<Json<MediaItem>, AppError> {
    req.validate()?;
    state.media_repo.find_by_id_for_user(&id, &user.user_id).await?;
    let updated = state
        .media_repo
        .update_status_rating(&id, &user.user_id, req.status.as_deref(), req.rating)
        .await?;
    Ok(Json(updated))
}

/// Feature: movies-series-manager, Property 16 & 17: deletes -> 204; a
/// subsequent fetch of the same id -> 404; wrong owner -> 403.
pub async fn delete_item(
    State(state): State<AppState>,
    Extension(user): Extension<AuthUser>,
    Path(id): Path<String>,
) -> Result<StatusCode, AppError> {
    let existing = state.media_repo.find_by_id_for_user(&id, &user.user_id).await?;
    state.media_repo.delete(&id, &user.user_id, &existing.id_imdb).await?;
    Ok(StatusCode::NO_CONTENT)
}
