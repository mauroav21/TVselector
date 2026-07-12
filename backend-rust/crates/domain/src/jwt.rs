use jsonwebtoken::{decode, encode, Algorithm, DecodingKey, EncodingKey, Header, Validation};
use serde::{Deserialize, Serialize};
use std::time::{SystemTime, UNIX_EPOCH};

/// Token lifetime in seconds. Property 4: exp - iat SHALL equal exactly 86400.
pub const EXPIRY_SECONDS: usize = 86_400;

#[derive(Debug, Serialize, Deserialize, Clone, PartialEq, Eq)]
pub struct Claims {
    pub sub: String,
    pub email: String,
    pub iat: usize,
    pub exp: usize,
}

#[derive(Debug, PartialEq, Eq)]
pub enum JwtError {
    Expired,
    Invalid,
}

/// Issues a new HS256 JWT with exp = iat + EXPIRY_SECONDS exactly.
pub fn issue(secret: &str, user_id: &str, email: &str) -> Result<String, jsonwebtoken::errors::Error> {
    let now = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .expect("system clock before epoch")
        .as_secs() as usize;
    let claims = Claims {
        sub: user_id.to_string(),
        email: email.to_string(),
        iat: now,
        exp: now + EXPIRY_SECONDS,
    };
    encode(
        &Header::new(Algorithm::HS256),
        &claims,
        &EncodingKey::from_secret(secret.as_bytes()),
    )
}

/// Verifies a JWT, rejecting any algorithm other than HS256 and distinguishing
/// expiry (Property: middleware returns "token expired") from any other
/// validation failure (middleware returns "unauthorized").
pub fn verify(secret: &str, token: &str) -> Result<Claims, JwtError> {
    let mut validation = Validation::new(Algorithm::HS256);
    validation.algorithms = vec![Algorithm::HS256];
    match decode::<Claims>(token, &DecodingKey::from_secret(secret.as_bytes()), &validation) {
        Ok(data) => Ok(data.claims),
        Err(e) => match e.kind() {
            jsonwebtoken::errors::ErrorKind::ExpiredSignature => Err(JwtError::Expired),
            _ => Err(JwtError::Invalid),
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    proptest! {
        // Feature: movies-series-manager, Property 4: exp - iat == 86400 exactly.
        #[test]
        fn property_4_exp_minus_iat_is_exactly_86400(
            user_id in "[a-zA-Z0-9]{1,26}",
            email in "[a-z]{1,10}@[a-z]{1,10}\\.[a-z]{2,3}",
            secret in "[a-zA-Z0-9]{8,64}",
        ) {
            let token = issue(&secret, &user_id, &email).unwrap();
            let claims = verify(&secret, &token).unwrap();
            prop_assert_eq!(claims.exp - claims.iat, EXPIRY_SECONDS);
            prop_assert_eq!(claims.sub, user_id);
            prop_assert_eq!(claims.email, email);
        }

        // Feature: movies-series-manager, Property 7 (partial): wrong secret always rejected.
        #[test]
        fn wrong_secret_is_always_invalid(
            user_id in "[a-zA-Z0-9]{1,26}",
            email in "[a-z]{1,10}@[a-z]{1,10}\\.[a-z]{2,3}",
            secret in "[a-zA-Z0-9]{8,64}",
            other_secret in "[a-zA-Z0-9]{8,64}",
        ) {
            prop_assume!(secret != other_secret);
            let token = issue(&secret, &user_id, &email).unwrap();
            let result = verify(&other_secret, &token);
            prop_assert_eq!(result, Err(JwtError::Invalid));
        }
    }
}
