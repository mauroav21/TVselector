use std::collections::HashMap;

use aws_sdk_dynamodb::error::ProvideErrorMetadata;
use aws_sdk_dynamodb::types::AttributeValue;
use aws_sdk_dynamodb::Client;
use domain::AppError;
use ulid::Ulid;

use crate::{get_opt_s, get_s, now_iso8601};

#[derive(Debug, Clone)]
pub struct UserRecord {
    pub user_id: String,
    pub email: String,
    pub password_hash: String,
}

pub struct UserRepo {
    client: Client,
    table: String,
}

impl UserRepo {
    pub fn new(client: Client, table: impl Into<String>) -> Self {
        Self {
            client,
            table: table.into(),
        }
    }

    /// Feature: movies-series-manager, Property 2: duplicate email -> AppError::DuplicateEmail (409).
    pub async fn create(&self, email: &str, password_hash: &str) -> Result<UserRecord, AppError> {
        let email_key = email.to_lowercase();
        let user_id = Ulid::new().to_string();

        let mut item = HashMap::new();
        item.insert("PK".to_string(), AttributeValue::S(format!("USER#{email_key}")));
        item.insert("SK".to_string(), AttributeValue::S("PROFILE".to_string()));
        item.insert("user_id".to_string(), AttributeValue::S(user_id.clone()));
        item.insert("email".to_string(), AttributeValue::S(email_key.clone()));
        item.insert(
            "password_hash".to_string(),
            AttributeValue::S(password_hash.to_string()),
        );
        item.insert("created_at".to_string(), AttributeValue::S(now_iso8601()));

        let result = self
            .client
            .put_item()
            .table_name(&self.table)
            .set_item(Some(item))
            .condition_expression("attribute_not_exists(PK)")
            .send()
            .await;

        match result {
            Ok(_) => Ok(UserRecord {
                user_id,
                email: email_key,
                password_hash: password_hash.to_string(),
            }),
            Err(e) if e.code() == Some("ConditionalCheckFailedException") => {
                Err(AppError::DuplicateEmail)
            }
            Err(_) => Err(AppError::Internal),
        }
    }

    pub async fn find_by_email(&self, email: &str) -> Result<Option<UserRecord>, AppError> {
        let email_key = email.to_lowercase();
        let result = self
            .client
            .get_item()
            .table_name(&self.table)
            .key("PK", AttributeValue::S(format!("USER#{email_key}")))
            .key("SK", AttributeValue::S("PROFILE".to_string()))
            .send()
            .await
            .map_err(|_| AppError::Internal)?;

        let Some(item) = result.item else {
            return Ok(None);
        };

        Ok(Some(UserRecord {
            user_id: get_s(&item, "user_id")?,
            email: get_opt_s(&item, "email").unwrap_or(email_key),
            password_hash: get_s(&item, "password_hash")?,
        }))
    }
}
