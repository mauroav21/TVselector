use axum::{extract::State, http::StatusCode, Json};
use domain::user::{LoginRequest, LoginResponse, RegisterRequest, RegisterResponse};
use domain::{jwt, AppError};

use crate::state::AppState;

/// Feature: movies-series-manager, Property 1 & 2: valid registration -> 201;
/// duplicate email -> 409 (enforced by UserRepo::create's conditional put).
pub async fn register(
    State(state): State<AppState>,
    Json(req): Json<RegisterRequest>,
) -> Result<(StatusCode, Json<RegisterResponse>), AppError> {
    req.validate()?;

    let password_hash = bcrypt::hash(&req.password, bcrypt::DEFAULT_COST).map_err(|_| AppError::Internal)?;
    let user = state.user_repo.create(&req.email, &password_hash).await?;

    Ok((StatusCode::CREATED, Json(RegisterResponse { email: user.email })))
}

/// Feature: movies-series-manager, Property 4 & 5: valid credentials -> JWT with
/// exp-iat=86400; invalid credentials -> 401 generic message (field not revealed).
pub async fn login(
    State(state): State<AppState>,
    Json(req): Json<LoginRequest>,
) -> Result<Json<LoginResponse>, AppError> {
    req.validate()?;

    let user = state
        .user_repo
        .find_by_email(&req.email)
        .await?
        .ok_or(AppError::InvalidCredentials)?;

    let valid = bcrypt::verify(&req.password, &user.password_hash).map_err(|_| AppError::Internal)?;
    if !valid {
        return Err(AppError::InvalidCredentials);
    }

    let token = jwt::issue(&state.jwt_secret, &user.user_id, &user.email).map_err(|_| AppError::Internal)?;
    Ok(Json(LoginResponse { token }))
}
