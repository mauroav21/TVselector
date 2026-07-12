use axum::{
    extract::{Request, State},
    http::header,
    middleware::Next,
    response::Response,
};
use domain::{jwt, AppError};

use crate::state::AppState;

/// The authenticated user, injected into request extensions by [`require_auth`]
/// and extracted by protected handlers via `Extension<AuthUser>`.
#[derive(Debug, Clone)]
pub struct AuthUser {
    pub user_id: String,
    #[allow(dead_code)] // carried for future audit logging; not read by handlers yet
    pub email: String,
}

/// Feature: movies-series-manager, Property 7: any protected request without a
/// valid `Authorization: Bearer <jwt>` header is rejected with 401, distinguishing
/// "unauthorized" (missing/malformed/bad signature/non-HS256) from "token expired".
pub async fn require_auth(
    State(state): State<AppState>,
    mut req: Request,
    next: Next,
) -> Result<Response, AppError> {
    let auth_header = req
        .headers()
        .get(header::AUTHORIZATION)
        .and_then(|v| v.to_str().ok());

    let token = match auth_header {
        Some(h) => {
            let mut parts = h.splitn(2, ' ');
            match (parts.next(), parts.next()) {
                (Some(scheme), Some(token)) if scheme.eq_ignore_ascii_case("bearer") && !token.is_empty() => {
                    token
                }
                _ => return Err(AppError::Unauthorized),
            }
        }
        None => return Err(AppError::Unauthorized),
    };

    let claims = jwt::verify(&state.jwt_secret, token).map_err(|e| match e {
        jwt::JwtError::Expired => AppError::TokenExpired,
        jwt::JwtError::Invalid => AppError::Unauthorized,
    })?;

    req.extensions_mut().insert(AuthUser {
        user_id: claims.sub,
        email: claims.email,
    });

    Ok(next.run(req).await)
}
