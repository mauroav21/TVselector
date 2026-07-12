use crate::errors::AppError;
use serde::{Deserialize, Serialize};

#[derive(Debug, Deserialize)]
pub struct RegisterRequest {
    pub email: String,
    pub password: String,
}

#[derive(Debug, Deserialize)]
pub struct LoginRequest {
    pub email: String,
    pub password: String,
}

#[derive(Debug, Serialize)]
pub struct RegisterResponse {
    pub email: String,
}

#[derive(Debug, Serialize)]
pub struct LoginResponse {
    pub token: String,
}

/// Mirrors Gin's `binding:"required,email"` closely enough for this app's needs:
/// exactly one '@', non-empty local/domain parts, domain contains a '.', no whitespace.
pub fn validate_email(email: &str) -> bool {
    if email.matches('@').count() != 1 || email.chars().any(|c| c.is_whitespace()) {
        return false;
    }
    let Some((local, domain)) = email.split_once('@') else {
        return false;
    };
    !local.is_empty() && !domain.is_empty() && domain.contains('.') && !domain.starts_with('.') && !domain.ends_with('.')
}

/// Mirrors Gin's `binding:"required,min=8,max=72"`.
pub fn validate_password(password: &str) -> bool {
    (8..=72).contains(&password.chars().count())
}

impl RegisterRequest {
    // Feature: movies-series-manager, Property 1 & 3: valid inputs succeed, invalid ones are rejected with 422.
    pub fn validate(&self) -> Result<(), AppError> {
        if !validate_email(&self.email) {
            return Err(AppError::Validation("email: invalid format".into()));
        }
        if !validate_password(&self.password) {
            return Err(AppError::Validation(
                "password: must be between 8 and 72 characters".into(),
            ));
        }
        Ok(())
    }
}

impl LoginRequest {
    pub fn validate(&self) -> Result<(), AppError> {
        if !validate_email(&self.email) {
            return Err(AppError::Validation("email: invalid format".into()));
        }
        if self.password.is_empty() {
            return Err(AppError::Validation("password: required".into()));
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    proptest! {
        // Feature: movies-series-manager, Property 3: valid email + password in [8,72] never fails validation.
        #[test]
        fn property_3_valid_inputs_always_pass(
            local in "[a-z]{1,10}",
            domain in "[a-z]{1,10}",
            tld in "[a-z]{2,3}",
            password in "[a-zA-Z0-9]{8,72}",
        ) {
            let email = format!("{local}@{domain}.{tld}");
            let req = RegisterRequest { email, password };
            prop_assert!(req.validate().is_ok());
        }

        // Feature: movies-series-manager, Property 3: password outside [8,72] always fails.
        #[test]
        fn property_3_out_of_range_password_always_fails(
            local in "[a-z]{1,10}",
            domain in "[a-z]{1,10}",
            tld in "[a-z]{2,3}",
            password in prop_oneof![
                "[a-zA-Z0-9]{0,7}",
                "[a-zA-Z0-9]{73,100}",
            ],
        ) {
            let email = format!("{local}@{domain}.{tld}");
            let req = RegisterRequest { email, password };
            prop_assert!(req.validate().is_err());
        }
    }
}
