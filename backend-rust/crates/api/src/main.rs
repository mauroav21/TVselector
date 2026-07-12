use lambda_http::{run, Error};

mod handlers;
mod middleware;
mod router;
mod state;

use state::AppState;

#[tokio::main]
async fn main() -> Result<(), Error> {
    tracing_subscriber::fmt()
        .with_max_level(tracing::Level::INFO)
        .without_time()
        .init();

    let state = AppState::from_env().await;
    let app = router::build(state);

    run(app).await
}
