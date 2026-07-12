use axum::{
    extract::{Query, State},
    Json,
};
use domain::AppError;
use serde::Deserialize;
use tmdb_client::SearchResult;

use crate::state::AppState;

#[derive(Debug, Deserialize)]
pub struct SearchParams {
    q: Option<String>,
}

/// Feature: movies-series-manager, Property 9 & 10: q must be 1-100 chars (else
/// 400); the TMDB API key never appears in the response (structurally guaranteed
/// since `SearchResult` has no field carrying it — see tmdb-client).
pub async fn search(
    State(state): State<AppState>,
    Query(params): Query<SearchParams>,
) -> Result<Json<Vec<SearchResult>>, AppError> {
    let q = params.q.unwrap_or_default();
    if q.is_empty() || q.chars().count() > 100 {
        return Err(AppError::BadRequest(
            "q must be between 1 and 100 characters".into(),
        ));
    }

    let results = state.tmdb.search(&q).await?;
    Ok(Json(results))
}
