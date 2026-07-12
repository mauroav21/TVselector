use domain::AppError;
use serde::{Deserialize, Serialize};

const BASE_URL: &str = "https://api.themoviedb.org";
const IMAGE_BASE: &str = "https://image.tmdb.org/t/p/w500";
const MAX_RESULTS: usize = 10;

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct SearchResult {
    pub id_imdb: String,
    pub titulo: String,
    pub tipo: String,
    pub poster_url: Option<String>,
}

#[derive(Debug, Deserialize)]
pub struct TmdbSearchResponse {
    #[serde(default)]
    results: Vec<TmdbItem>,
}

#[derive(Debug, Deserialize)]
struct TmdbItem {
    id: i64,
    #[serde(default)]
    title: Option<String>,
    #[serde(default)]
    name: Option<String>,
    #[serde(default)]
    media_type: Option<String>,
    #[serde(default)]
    poster_path: Option<String>,
}

/// Pure mapping function isolated from network IO for direct property testing.
/// Feature: movies-series-manager, Property 8: result length == min(N, 10), each
/// element has id_imdb/titulo/tipo(movie|series)/poster_url(string|null); "person"
/// results are dropped.
pub fn map_results(response: &TmdbSearchResponse) -> Vec<SearchResult> {
    response
        .results
        .iter()
        .filter_map(|item| {
            let media_type = item.media_type.as_deref()?;
            let (titulo, tipo) = match media_type {
                "movie" => (item.title.clone().unwrap_or_default(), "movie"),
                "tv" => (item.name.clone().unwrap_or_default(), "series"),
                _ => return None,
            };
            let poster_url = item
                .poster_path
                .as_ref()
                .filter(|p| !p.is_empty())
                .map(|p| format!("{IMAGE_BASE}{p}"));
            Some(SearchResult {
                id_imdb: format!("tmdb-{}", item.id),
                titulo,
                tipo: tipo.to_string(),
                poster_url,
            })
        })
        .take(MAX_RESULTS)
        .collect()
}

pub struct TmdbClient {
    api_key: String,
    http: reqwest::Client,
}

impl TmdbClient {
    pub fn new(api_key: impl Into<String>) -> Self {
        Self {
            api_key: api_key.into(),
            http: reqwest::Client::builder()
                .timeout(std::time::Duration::from_secs(5))
                .build()
                .expect("failed to build reqwest client"),
        }
    }

    /// Feature: movies-series-manager, Property 10: the API key is a Bearer
    /// header sent to TMDB only — it is never placed on `SearchResult` and
    /// therefore structurally cannot appear in any response this proxy returns.
    pub async fn search(&self, query: &str) -> Result<Vec<SearchResult>, AppError> {
        let url = format!(
            "{BASE_URL}/3/search/multi?query={}&include_adult=false&language=es-MX&page=1",
            urlencoding::encode(query)
        );

        let response = self
            .http
            .get(&url)
            .bearer_auth(&self.api_key)
            .header("Accept", "application/json")
            .send()
            .await
            .map_err(|_| AppError::Upstream)?;

        if !response.status().is_success() {
            return Err(AppError::Upstream);
        }

        let parsed: TmdbSearchResponse = response.json().await.map_err(|_| AppError::Upstream)?;
        Ok(map_results(&parsed))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    fn arb_item() -> impl Strategy<Value = TmdbItem> {
        (
            any::<i64>(),
            prop_oneof![Just("movie".to_string()), Just("tv".to_string()), Just("person".to_string())],
            "[a-zA-Z ]{1,20}",
            prop::option::of("[a-zA-Z0-9/]{1,20}"),
        )
            .prop_map(|(id, media_type, name, poster_path)| TmdbItem {
                id,
                title: Some(name.clone()),
                name: Some(name),
                media_type: Some(media_type),
                poster_path,
            })
    }

    proptest! {
        // Feature: movies-series-manager, Property 8: len == min(N, 10), fields well-formed, "person" dropped.
        #[test]
        fn property_8_maps_and_limits_results(items in prop::collection::vec(arb_item(), 0..30)) {
            let expected_non_person = items.iter().filter(|i| i.media_type.as_deref() != Some("person")).count();
            let response = TmdbSearchResponse { results: items };
            let mapped = map_results(&response);

            prop_assert_eq!(mapped.len(), expected_non_person.min(10));
            for r in &mapped {
                prop_assert!(r.tipo == "movie" || r.tipo == "series");
                prop_assert!(r.id_imdb.starts_with("tmdb-"));
            }
        }
    }
}
