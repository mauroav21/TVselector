use std::sync::Arc;

use aws_config::BehaviorVersion;
use repo_dynamo::{MediaRepo, UserRepo};
use tmdb_client::TmdbClient;

#[derive(Clone)]
pub struct AppState {
    pub user_repo: Arc<UserRepo>,
    pub media_repo: Arc<MediaRepo>,
    pub tmdb: Arc<TmdbClient>,
    pub jwt_secret: Arc<String>,
}

impl AppState {
    pub async fn from_env() -> Self {
        let table_name = std::env::var("TABLE_NAME").expect("TABLE_NAME env var required");
        let config = aws_config::load_defaults(BehaviorVersion::latest()).await;

        let mut ddb_builder = aws_sdk_dynamodb::config::Builder::from(&config);
        if let Ok(endpoint) = std::env::var("DYNAMODB_ENDPOINT_URL") {
            ddb_builder = ddb_builder.endpoint_url(endpoint);
        }
        let ddb_client = aws_sdk_dynamodb::Client::from_conf(ddb_builder.build());

        let jwt_secret = resolve_secret("JWT_SECRET", "JWT_SECRET_PARAM", &config).await;
        let tmdb_api_key = resolve_secret("TMDB_API_KEY", "TMDB_API_KEY_PARAM", &config).await;

        Self {
            user_repo: Arc::new(UserRepo::new(ddb_client.clone(), table_name.clone())),
            media_repo: Arc::new(MediaRepo::new(ddb_client, table_name)),
            tmdb: Arc::new(TmdbClient::new(tmdb_api_key)),
            jwt_secret: Arc::new(jwt_secret),
        }
    }
}

/// Resolves a secret directly from an env var when present (local dev via
/// `cargo lambda watch --env-file`), otherwise fetches it once at cold start
/// from SSM Parameter Store (production Lambda) and keeps it cached for the
/// lifetime of the warm execution environment.
async fn resolve_secret(direct_env: &str, param_env: &str, config: &aws_config::SdkConfig) -> String {
    if let Ok(value) = std::env::var(direct_env) {
        return value;
    }
    let param_name = std::env::var(param_env)
        .unwrap_or_else(|_| panic!("either {direct_env} or {param_env} must be set"));
    let ssm = aws_sdk_ssm::Client::new(config);
    let resp = ssm
        .get_parameter()
        .name(param_name)
        .with_decryption(true)
        .send()
        .await
        .expect("failed to fetch SSM parameter");
    resp.parameter
        .and_then(|p| p.value)
        .expect("SSM parameter has no value")
}
