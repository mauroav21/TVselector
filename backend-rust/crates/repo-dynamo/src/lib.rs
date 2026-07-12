pub mod client;
pub mod media;
pub mod users;

pub use client::build_client;
pub use media::MediaRepo;
pub use users::UserRepo;

use std::collections::HashMap;

use aws_sdk_dynamodb::types::AttributeValue;
use domain::AppError;

pub(crate) fn now_iso8601() -> String {
    chrono::Utc::now().to_rfc3339()
}

pub(crate) fn get_s(item: &HashMap<String, AttributeValue>, key: &str) -> Result<String, AppError> {
    item.get(key)
        .and_then(|v| v.as_s().ok())
        .cloned()
        .ok_or(AppError::Internal)
}

pub(crate) fn get_opt_s(item: &HashMap<String, AttributeValue>, key: &str) -> Option<String> {
    item.get(key).and_then(|v| v.as_s().ok()).cloned()
}

pub(crate) fn get_opt_i32(item: &HashMap<String, AttributeValue>, key: &str) -> Option<i32> {
    item.get(key)
        .and_then(|v| v.as_n().ok())
        .and_then(|s| s.parse().ok())
}
