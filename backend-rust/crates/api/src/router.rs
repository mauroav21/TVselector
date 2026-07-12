use axum::{
    middleware::from_fn_with_state,
    routing::{get, post},
    Router,
};

use crate::{handlers, middleware::auth_layer::require_auth, state::AppState};

pub fn build(state: AppState) -> Router {
    let protected = Router::new()
        .route("/search", get(handlers::search::search))
        .route(
            "/media",
            get(handlers::media::list).post(handlers::media::create),
        )
        .route(
            "/media/:id",
            axum::routing::patch(handlers::media::patch_item).delete(handlers::media::delete_item),
        )
        .layer(from_fn_with_state(state.clone(), require_auth));

    let public = Router::new()
        .route("/register", post(handlers::auth::register))
        .route("/login", post(handlers::auth::login));

    Router::new()
        .merge(public)
        .merge(protected)
        .with_state(state)
}
