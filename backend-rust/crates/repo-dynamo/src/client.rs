use aws_config::BehaviorVersion;
use aws_sdk_dynamodb::Client;

/// Builds a DynamoDB client. If `DYNAMODB_ENDPOINT_URL` is set (local dev via
/// DynamoDB Local), requests are routed there instead of real AWS.
pub async fn build_client() -> Client {
    let config = aws_config::load_defaults(BehaviorVersion::latest()).await;
    let mut builder = aws_sdk_dynamodb::config::Builder::from(&config);
    if let Ok(endpoint) = std::env::var("DYNAMODB_ENDPOINT_URL") {
        builder = builder.endpoint_url(endpoint);
    }
    Client::from_conf(builder.build())
}
