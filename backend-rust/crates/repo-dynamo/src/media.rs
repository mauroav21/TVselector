use std::collections::HashMap;

use aws_sdk_dynamodb::error::ProvideErrorMetadata;
use aws_sdk_dynamodb::types::{AttributeValue, Delete, Put, TransactWriteItem};
use aws_sdk_dynamodb::Client;
use domain::media::MediaItem;
use domain::AppError;
use ulid::Ulid;

use crate::{get_opt_i32, get_opt_s, get_s, now_iso8601};

pub struct MediaRepo {
    client: Client,
    table: String,
}

impl MediaRepo {
    pub fn new(client: Client, table: impl Into<String>) -> Self {
        Self {
            client,
            table: table.into(),
        }
    }

    /// Feature: movies-series-manager, Property 11 & 12: always creates with
    /// status=pendiente/rating=null; duplicate (user, id_imdb) -> 409.
    /// The lock item's `attribute_not_exists(PK)` condition is what enforces
    /// per-user id_imdb uniqueness atomically alongside the data + pointer items.
    #[allow(clippy::too_many_arguments)]
    pub async fn create(
        &self,
        user_id: &str,
        id_imdb: &str,
        titulo: &str,
        tipo: &str,
        poster_url: Option<&str>,
    ) -> Result<MediaItem, AppError> {
        let media_id = Ulid::new().to_string();
        let now = now_iso8601();

        let mut data_item = HashMap::new();
        data_item.insert("PK".to_string(), AttributeValue::S(format!("USER#{user_id}")));
        data_item.insert("SK".to_string(), AttributeValue::S(format!("MEDIA#{media_id}")));
        data_item.insert("id".to_string(), AttributeValue::S(media_id.clone()));
        data_item.insert("user_id".to_string(), AttributeValue::S(user_id.to_string()));
        data_item.insert("id_imdb".to_string(), AttributeValue::S(id_imdb.to_string()));
        data_item.insert("titulo".to_string(), AttributeValue::S(titulo.to_string()));
        data_item.insert("tipo".to_string(), AttributeValue::S(tipo.to_string()));
        data_item.insert(
            "poster_url".to_string(),
            match poster_url {
                Some(p) => AttributeValue::S(p.to_string()),
                None => AttributeValue::Null(true),
            },
        );
        data_item.insert(
            "status".to_string(),
            AttributeValue::S(domain::media::STATUS_PENDIENTE.to_string()),
        );
        data_item.insert("rating".to_string(), AttributeValue::Null(true));
        data_item.insert("created_at".to_string(), AttributeValue::S(now.clone()));
        data_item.insert("updated_at".to_string(), AttributeValue::S(now.clone()));

        let mut lock_item = HashMap::new();
        lock_item.insert("PK".to_string(), AttributeValue::S(format!("USER#{user_id}")));
        lock_item.insert(
            "SK".to_string(),
            AttributeValue::S(format!("IMDBLOCK#{id_imdb}")),
        );
        lock_item.insert("media_id".to_string(), AttributeValue::S(media_id.clone()));

        let mut pointer_item = HashMap::new();
        pointer_item.insert(
            "PK".to_string(),
            AttributeValue::S(format!("MEDIAID#{media_id}")),
        );
        pointer_item.insert("SK".to_string(), AttributeValue::S("POINTER".to_string()));
        pointer_item.insert("user_id".to_string(), AttributeValue::S(user_id.to_string()));
        pointer_item.insert("id_imdb".to_string(), AttributeValue::S(id_imdb.to_string()));

        let transact_items = vec![
            TransactWriteItem::builder()
                .put(
                    Put::builder()
                        .table_name(&self.table)
                        .set_item(Some(data_item))
                        .build()
                        .map_err(|_| AppError::Internal)?,
                )
                .build(),
            TransactWriteItem::builder()
                .put(
                    Put::builder()
                        .table_name(&self.table)
                        .set_item(Some(lock_item))
                        .condition_expression("attribute_not_exists(PK)")
                        .build()
                        .map_err(|_| AppError::Internal)?,
                )
                .build(),
            TransactWriteItem::builder()
                .put(
                    Put::builder()
                        .table_name(&self.table)
                        .set_item(Some(pointer_item))
                        .build()
                        .map_err(|_| AppError::Internal)?,
                )
                .build(),
        ];

        self.client
            .transact_write_items()
            .set_transact_items(Some(transact_items))
            .send()
            .await
            .map_err(|e| {
                // Only the lock item carries a condition expression in this
                // transaction, so any cancellation means the id_imdb is a duplicate.
                if e.code() == Some("TransactionCanceledException") {
                    AppError::DuplicateImdb
                } else {
                    AppError::Internal
                }
            })?;

        Ok(MediaItem {
            id: media_id,
            user_id: user_id.to_string(),
            id_imdb: id_imdb.to_string(),
            titulo: titulo.to_string(),
            tipo: tipo.to_string(),
            poster_url: poster_url.map(|s| s.to_string()),
            status: domain::media::STATUS_PENDIENTE.to_string(),
            rating: None,
            created_at: now.clone(),
            updated_at: now,
        })
    }

    /// Feature: movies-series-manager, Property 13: returns exactly the user's items, never null.
    pub async fn list_by_user(&self, user_id: &str) -> Result<Vec<MediaItem>, AppError> {
        let result = self
            .client
            .query()
            .table_name(&self.table)
            .key_condition_expression("PK = :pk AND begins_with(SK, :prefix)")
            .expression_attribute_values(":pk", AttributeValue::S(format!("USER#{user_id}")))
            .expression_attribute_values(":prefix", AttributeValue::S("MEDIA#".to_string()))
            .send()
            .await
            .map_err(|_| AppError::Internal)?;

        result
            .items
            .unwrap_or_default()
            .iter()
            .map(item_to_media)
            .collect()
    }

    /// Feature: movies-series-manager, Property 17: not-found -> 404, wrong owner -> 403.
    /// Existence is checked (via the pointer item) strictly before ownership,
    /// matching the original Go repository's FindByIDAndUserID order.
    pub async fn find_by_id_for_user(
        &self,
        media_id: &str,
        user_id: &str,
    ) -> Result<MediaItem, AppError> {
        let pointer = self
            .client
            .get_item()
            .table_name(&self.table)
            .key("PK", AttributeValue::S(format!("MEDIAID#{media_id}")))
            .key("SK", AttributeValue::S("POINTER".to_string()))
            .consistent_read(true)
            .send()
            .await
            .map_err(|_| AppError::Internal)?;

        let Some(pointer_item) = pointer.item else {
            return Err(AppError::NotFound);
        };

        let owner_id = get_s(&pointer_item, "user_id")?;
        if owner_id != user_id {
            return Err(AppError::Forbidden);
        }

        let data = self
            .client
            .get_item()
            .table_name(&self.table)
            .key("PK", AttributeValue::S(format!("USER#{user_id}")))
            .key("SK", AttributeValue::S(format!("MEDIA#{media_id}")))
            .consistent_read(true)
            .send()
            .await
            .map_err(|_| AppError::Internal)?;

        let Some(data_item) = data.item else {
            return Err(AppError::NotFound);
        };

        item_to_media(&data_item)
    }

    /// Feature: movies-series-manager, Property 14: updates only the provided fields.
    pub async fn update_status_rating(
        &self,
        media_id: &str,
        user_id: &str,
        status: Option<&str>,
        rating: Option<i32>,
    ) -> Result<MediaItem, AppError> {
        let now = now_iso8601();
        let mut set_clauses = vec!["updated_at = :updated_at".to_string()];
        let mut expr_values: HashMap<String, AttributeValue> = HashMap::new();
        expr_values.insert(":updated_at".to_string(), AttributeValue::S(now));

        if let Some(status) = status {
            set_clauses.push("#status = :status".to_string());
            expr_values.insert(":status".to_string(), AttributeValue::S(status.to_string()));
        }
        if let Some(rating) = rating {
            set_clauses.push("rating = :rating".to_string());
            expr_values.insert(":rating".to_string(), AttributeValue::N(rating.to_string()));
        }

        let update_expression = format!("SET {}", set_clauses.join(", "));

        let mut request = self
            .client
            .update_item()
            .table_name(&self.table)
            .key("PK", AttributeValue::S(format!("USER#{user_id}")))
            .key("SK", AttributeValue::S(format!("MEDIA#{media_id}")))
            .update_expression(update_expression)
            .set_expression_attribute_values(Some(expr_values));

        if status.is_some() {
            request = request.expression_attribute_names("#status", "status");
        }

        request.send().await.map_err(|_| AppError::Internal)?;

        self.find_by_id_for_user(media_id, user_id).await
    }

    /// Feature: movies-series-manager, Property 16: deletes all 3 items atomically
    /// so a subsequent find immediately 404s.
    pub async fn delete(&self, media_id: &str, user_id: &str, id_imdb: &str) -> Result<(), AppError> {
        let transact_items = vec![
            TransactWriteItem::builder()
                .delete(
                    Delete::builder()
                        .table_name(&self.table)
                        .key("PK", AttributeValue::S(format!("USER#{user_id}")))
                        .key("SK", AttributeValue::S(format!("MEDIA#{media_id}")))
                        .build()
                        .map_err(|_| AppError::Internal)?,
                )
                .build(),
            TransactWriteItem::builder()
                .delete(
                    Delete::builder()
                        .table_name(&self.table)
                        .key("PK", AttributeValue::S(format!("USER#{user_id}")))
                        .key("SK", AttributeValue::S(format!("IMDBLOCK#{id_imdb}")))
                        .build()
                        .map_err(|_| AppError::Internal)?,
                )
                .build(),
            TransactWriteItem::builder()
                .delete(
                    Delete::builder()
                        .table_name(&self.table)
                        .key("PK", AttributeValue::S(format!("MEDIAID#{media_id}")))
                        .key("SK", AttributeValue::S("POINTER".to_string()))
                        .build()
                        .map_err(|_| AppError::Internal)?,
                )
                .build(),
        ];

        self.client
            .transact_write_items()
            .set_transact_items(Some(transact_items))
            .send()
            .await
            .map_err(|_| AppError::Internal)?;

        Ok(())
    }
}

fn item_to_media(item: &HashMap<String, AttributeValue>) -> Result<MediaItem, AppError> {
    Ok(MediaItem {
        id: get_s(item, "id")?,
        user_id: get_s(item, "user_id")?,
        id_imdb: get_s(item, "id_imdb")?,
        titulo: get_s(item, "titulo")?,
        tipo: get_s(item, "tipo")?,
        poster_url: get_opt_s(item, "poster_url"),
        status: get_s(item, "status")?,
        rating: get_opt_i32(item, "rating"),
        created_at: get_s(item, "created_at")?,
        updated_at: get_s(item, "updated_at")?,
    })
}
