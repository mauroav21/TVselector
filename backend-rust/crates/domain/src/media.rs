use crate::errors::AppError;
use serde::{Deserialize, Serialize};

pub const STATUS_PENDIENTE: &str = "pendiente";
pub const STATUS_EN_PROGRESO: &str = "en_progreso";
pub const STATUS_VISTO: &str = "visto";
pub const TIPO_MOVIE: &str = "movie";
pub const TIPO_SERIES: &str = "series";

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct MediaItem {
    pub id: String,
    pub user_id: String,
    pub id_imdb: String,
    pub titulo: String,
    pub tipo: String,
    pub poster_url: Option<String>,
    pub status: String,
    pub rating: Option<i32>,
    pub created_at: String,
    pub updated_at: String,
}

#[derive(Debug, Deserialize)]
pub struct CreateMediaRequest {
    pub id_imdb: String,
    pub titulo: String,
    pub tipo: String,
    pub poster_url: Option<String>,
}

impl CreateMediaRequest {
    pub fn validate(&self) -> Result<(), AppError> {
        if self.id_imdb.trim().is_empty() {
            return Err(AppError::Validation("id_imdb: required".into()));
        }
        if self.titulo.trim().is_empty() {
            return Err(AppError::Validation("titulo: required".into()));
        }
        if self.tipo != TIPO_MOVIE && self.tipo != TIPO_SERIES {
            return Err(AppError::Validation("tipo: must be movie or series".into()));
        }
        Ok(())
    }
}

#[derive(Debug, Deserialize, Default)]
#[serde(default)]
pub struct PatchMediaRequest {
    pub status: Option<String>,
    pub rating: Option<i32>,
}

impl PatchMediaRequest {
    // Feature: movies-series-manager, Property 14 & 15: valid values -> Ok, invalid -> 422.
    pub fn validate(&self) -> Result<(), AppError> {
        if let Some(status) = &self.status {
            if status != STATUS_PENDIENTE && status != STATUS_EN_PROGRESO && status != STATUS_VISTO {
                return Err(AppError::Validation(
                    "status: must be pendiente, en_progreso, or visto".into(),
                ));
            }
        }
        if let Some(rating) = self.rating {
            if !(1..=5).contains(&rating) {
                return Err(AppError::Validation(
                    "rating: must be between 1 and 5".into(),
                ));
            }
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    proptest! {
        // Feature: movies-series-manager, Property 15: invalid status or out-of-range rating always fails.
        #[test]
        fn property_15_invalid_status_always_fails(status in "[a-z]{1,15}") {
            prop_assume!(status != STATUS_PENDIENTE && status != STATUS_EN_PROGRESO && status != STATUS_VISTO);
            let req = PatchMediaRequest { status: Some(status), rating: None };
            prop_assert!(req.validate().is_err());
        }

        #[test]
        fn property_15_out_of_range_rating_always_fails(rating in prop_oneof![i32::MIN..=0, 6..=i32::MAX]) {
            let req = PatchMediaRequest { status: None, rating: Some(rating) };
            prop_assert!(req.validate().is_err());
        }

        // Feature: movies-series-manager, Property 14: valid status/rating combinations always pass.
        #[test]
        fn property_14_valid_values_always_pass(
            status in prop_oneof![
                Just(STATUS_PENDIENTE.to_string()),
                Just(STATUS_EN_PROGRESO.to_string()),
                Just(STATUS_VISTO.to_string()),
            ],
            rating in 1..=5i32,
        ) {
            let req = PatchMediaRequest { status: Some(status), rating: Some(rating) };
            prop_assert!(req.validate().is_ok());
        }
    }
}
