//! Integration tests against a real DynamoDB (Local by default). These are
//! `#[ignore]`d by default since they need a running table; run them with:
//!
//!   docker compose -f ../../../docker-compose.dev.yml up -d
//!   pnpm --filter infra local-table   # creates the tvselector-media table
//!   DYNAMODB_ENDPOINT_URL=http://localhost:8000 cargo test -- --ignored
//!
//! They validate the transactional mechanics that the domain-level proptest
//! suites (in `domain`/`tmdb-client`) can't reach: DynamoDB's conditional
//! writes and the pointer-item ownership lookup.

use domain::AppError;
use repo_dynamo::{build_client, MediaRepo, UserRepo};

async fn media_repo() -> MediaRepo {
    let client = build_client().await;
    MediaRepo::new(client, "tvselector-media")
}

async fn user_repo() -> UserRepo {
    let client = build_client().await;
    UserRepo::new(client, "tvselector-media")
}

fn unique_suffix() -> String {
    ulid::Ulid::new().to_string()
}

#[tokio::test]
#[ignore]
async fn property_2_duplicate_email_is_rejected() {
    let repo = user_repo().await;
    let email = format!("{}@example.com", unique_suffix());

    repo.create(&email, "hash1").await.expect("first create should succeed");
    let result = repo.create(&email, "hash2").await;

    assert!(matches!(result, Err(AppError::DuplicateEmail)));
}

#[tokio::test]
#[ignore]
async fn property_12_duplicate_id_imdb_per_user_is_rejected() {
    let repo = media_repo().await;
    let user_id = unique_suffix();
    let id_imdb = format!("tmdb-{}", unique_suffix());

    repo.create(&user_id, &id_imdb, "Title A", "movie", None)
        .await
        .expect("first create should succeed");
    let result = repo.create(&user_id, &id_imdb, "Title B", "movie", None).await;

    assert!(matches!(result, Err(AppError::DuplicateImdb)));
}

#[tokio::test]
#[ignore]
async fn property_13_list_returns_exactly_created_items() {
    let repo = media_repo().await;
    let user_id = unique_suffix();

    for i in 0..5 {
        repo.create(&user_id, &format!("tmdb-{i}-{}", unique_suffix()), "T", "movie", None)
            .await
            .unwrap();
    }

    let items = repo.list_by_user(&user_id).await.unwrap();
    assert_eq!(items.len(), 5);
}

#[tokio::test]
#[ignore]
async fn property_17_ownership_check_distinguishes_403_from_404() {
    let repo = media_repo().await;
    let owner = unique_suffix();
    let other_user = unique_suffix();

    let item = repo
        .create(&owner, &format!("tmdb-{}", unique_suffix()), "T", "movie", None)
        .await
        .unwrap();

    // Wrong owner -> 403.
    let forbidden = repo.find_by_id_for_user(&item.id, &other_user).await;
    assert!(matches!(forbidden, Err(AppError::Forbidden)));

    // Nonexistent id -> 404.
    let not_found = repo.find_by_id_for_user("nonexistent", &owner).await;
    assert!(matches!(not_found, Err(AppError::NotFound)));

    // Correct owner -> Ok.
    let found = repo.find_by_id_for_user(&item.id, &owner).await;
    assert!(found.is_ok());
}

#[tokio::test]
#[ignore]
async fn property_16_delete_then_get_is_404() {
    let repo = media_repo().await;
    let user_id = unique_suffix();

    let item = repo
        .create(&user_id, &format!("tmdb-{}", unique_suffix()), "T", "movie", None)
        .await
        .unwrap();

    repo.delete(&item.id, &user_id, &item.id_imdb).await.unwrap();

    let result = repo.find_by_id_for_user(&item.id, &user_id).await;
    assert!(matches!(result, Err(AppError::NotFound)));
}

#[tokio::test]
#[ignore]
async fn property_14_update_status_and_rating() {
    let repo = media_repo().await;
    let user_id = unique_suffix();

    let item = repo
        .create(&user_id, &format!("tmdb-{}", unique_suffix()), "T", "movie", None)
        .await
        .unwrap();
    assert_eq!(item.status, "pendiente");
    assert_eq!(item.rating, None);

    let updated = repo
        .update_status_rating(&item.id, &user_id, Some("visto"), Some(5))
        .await
        .unwrap();

    assert_eq!(updated.status, "visto");
    assert_eq!(updated.rating, Some(5));
}
