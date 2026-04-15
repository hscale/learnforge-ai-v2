//! Axum HTTP server — webhook receiver + internal API.
//!
//! Exposes:
//! - POST /webhooks/:channel — receive platform webhooks (Telegram, Slack, etc.)
//! - POST /internal/send     — send a message through a channel (called by agent/SaaS-Core)
//! - GET  /health             — health check
//! - GET  /channels           — list active channels and their status

use axum::{
    extract::{Json, Path, State},
    http::StatusCode,
    routing::{get, post},
    Router,
};
use std::sync::Arc;
use tokio::sync::mpsc;

use crate::gateway::Gateway;
use crate::types::OutboundMessage;

/// Shared application state.
pub struct AppState {
    pub gateway: Arc<Gateway>,
    pub store: Option<Arc<dyn crate::store::ChannelStore>>,
}

/// Build the Axum router, optionally merging an admin sub-router.
pub fn router(state: Arc<AppState>, admin_router: Option<Router>) -> Router {
    let app = Router::new()
        .route("/health", get(health))
        .route("/channels", get(list_channels))
        .route("/internal/send", post(send_message))
        .route("/webhooks/:channel", post(webhook_handler))
        .with_state(state);

    if let Some(admin) = admin_router {
        app.merge(admin)
    } else {
        app
    }
}

async fn health() -> &'static str {
    "ok"
}

async fn list_channels(
    State(state): State<Arc<AppState>>,
) -> Json<serde_json::Value> {
    let channels = state.gateway.channel_status().await;
    Json(serde_json::json!({ "channels": channels }))
}

/// Internal API: send a message through a specific channel.
///
/// Accepts either `channel` (direct channel name) or `channel_type` (lookup
/// by type, optionally scoped by `tenant_id`).
#[derive(serde::Deserialize)]
struct SendRequest {
    /// Direct channel name (legacy / file mode).
    channel: Option<String>,
    /// Channel type for tenant-scoped lookup (e.g. "telegram", "email").
    channel_type: Option<String>,
    /// Tenant ID for multi-tenant channel lookup.
    tenant_id: Option<String>,
    /// Channel instance ID for exact instance lookup.
    channel_instance_id: Option<String>,
    /// The message to send.
    message: OutboundMessage,
}

async fn send_message(
    State(state): State<Arc<AppState>>,
    Json(req): Json<SendRequest>,
) -> Result<Json<serde_json::Value>, (StatusCode, String)> {
    // Resolve channel: try in-memory first, then DB store
    let channel_name = req.channel.clone()
        .or(req.channel_type.clone())
        .unwrap_or_default();

    // Try sending via in-memory registered channels first
    if !channel_name.is_empty() {
        if let Ok(()) = state.gateway.send(&channel_name, &req.message).await {
            return Ok(Json(serde_json::json!({ "status": "sent", "channel": channel_name })));
        }
    }

    // Fall back to DB store: look up channel instance and send on-demand
    if let Some(ref store) = state.store {
        let tenant_id = req.tenant_id.as_deref().unwrap_or("");
        let ch_type = req.channel_type.as_deref().unwrap_or(&channel_name);

        // Find a matching enabled channel instance
        let instances = store.list_by_tenant(tenant_id).await
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, format!("store lookup failed: {e}")))?;

        let instance = instances.iter()
            .find(|i| i.enabled && i.channel_type == ch_type)
            .or_else(|| instances.iter().find(|i| i.enabled));

        if let Some(inst) = instance {
            // On-demand send based on channel type
            match inst.channel_type.as_str() {
                "zalo_personal" => {
                    // Extract credentials from instance config, create adapter, send
                    let creds_json = inst.config.clone();
                    let creds: Result<crate::channels::zalo_auth::ZaloCredentials, _> =
                        serde_json::from_value(creds_json);

                    match creds {
                        Ok(c) => {
                            let channel = crate::channels::zalo::ZaloPersonalChannel::from_credentials(c);
                            use crate::channels::traits::Channel as _;
                            let out = crate::channels::traits::SendMessage::new(
                                &req.message.content,
                                &req.message.recipient,
                            );
                            channel.send(&out).await
                                .map_err(|e| (StatusCode::BAD_GATEWAY, format!("zalo send failed: {e}")))?;

                            return Ok(Json(serde_json::json!({
                                "status": "sent",
                                "channel": "zalo_personal",
                                "instance_id": inst.id.to_string(),
                            })));
                        }
                        Err(e) => {
                            return Err((StatusCode::BAD_REQUEST,
                                format!("invalid zalo credentials in channel instance: {e}")));
                        }
                    }
                }
                "zalo_oa" => {
                    let token = inst.config.get("oa_access_token")
                        .and_then(|v| v.as_str())
                        .unwrap_or("");
                    let app_id = inst.config.get("app_id")
                        .and_then(|v| v.as_str())
                        .unwrap_or("");
                    if token.is_empty() {
                        return Err((StatusCode::BAD_REQUEST, "zalo_oa: oa_access_token not configured".into()));
                    }
                    let oa_secret_key = inst.config.get("oa_secret_key")
                        .and_then(|v| v.as_str())
                        .map(|s| s.to_string());
                    let channel = crate::channels::zalo::ZaloOAChannel::new(
                        token.to_string(), app_id.to_string(), oa_secret_key.clone(),
                    );
                    use crate::channels::traits::Channel as _;
                    let out = crate::channels::traits::SendMessage::new(
                        &req.message.content,
                        &req.message.recipient,
                    );

                    // Try send; on auth failure, attempt token refresh and retry once
                    let send_result = channel.send(&out).await;
                    match send_result {
                        Ok(()) => {
                            return Ok(Json(serde_json::json!({
                                "status": "sent",
                                "channel": "zalo_oa",
                                "instance_id": inst.id.to_string(),
                            })));
                        }
                        Err(ref e) => {
                            let err_str = e.to_string().to_lowercase();
                            let is_auth_error = err_str.contains("access_token")
                                || err_str.contains("401")
                                || err_str.contains("unauthorized")
                                || err_str.contains("expired")
                                || err_str.contains("code -216")
                                || err_str.contains("code -217");

                            if !is_auth_error {
                                return Err((StatusCode::BAD_GATEWAY, format!("zalo_oa send failed: {e}")));
                            }

                            // Attempt token refresh
                            let refresh_token = inst.config.get("refresh_token")
                                .and_then(|v| v.as_str())
                                .unwrap_or("");
                            let secret_key = inst.config.get("secret_key")
                                .and_then(|v| v.as_str())
                                .unwrap_or("");

                            if refresh_token.is_empty() || app_id.is_empty() || secret_key.is_empty() {
                                return Err((StatusCode::BAD_GATEWAY,
                                    format!("zalo_oa send failed (auth error, no refresh_token/secret_key configured): {e}")));
                            }

                            tracing::info!("zalo_oa: auth error, attempting token refresh for instance {}", inst.id);

                            let new_token = refresh_zalo_oa_token(
                                store.as_ref(),
                                inst.id,
                                &inst.config,
                                app_id,
                                secret_key,
                                refresh_token,
                            ).await.map_err(|re| (StatusCode::BAD_GATEWAY,
                                format!("zalo_oa send failed and token refresh also failed: send={e}, refresh={re}")))?;

                            // Retry with refreshed token
                            let channel2 = crate::channels::zalo::ZaloOAChannel::new(
                                new_token, app_id.to_string(), oa_secret_key,
                            );
                            channel2.send(&out).await
                                .map_err(|e2| (StatusCode::BAD_GATEWAY,
                                    format!("zalo_oa send failed after token refresh: {e2}")))?;

                            return Ok(Json(serde_json::json!({
                                "status": "sent",
                                "channel": "zalo_oa",
                                "instance_id": inst.id.to_string(),
                                "token_refreshed": true,
                            })));
                        }
                    }
                }
                _ => {
                    return Err((StatusCode::NOT_IMPLEMENTED,
                        format!("on-demand send not implemented for channel type: {}", inst.channel_type)));
                }
            }
        }
    }

    Err((StatusCode::NOT_FOUND,
        format!("no channel found for type '{}'. Configure a channel in Settings first.", channel_name)))
}

/// Refresh Zalo OA access token using the refresh_token grant.
///
/// On success, updates the channel instance config in the DB with the new
/// access_token (and new refresh_token if provided by Zalo) and returns the
/// new access token string.
async fn refresh_zalo_oa_token(
    store: &dyn crate::store::ChannelStore,
    instance_id: uuid::Uuid,
    current_config: &serde_json::Value,
    app_id: &str,
    secret_key: &str,
    refresh_token: &str,
) -> Result<String, String> {
    let client = reqwest::Client::new();
    let resp = client
        .post("https://oauth.zaloapp.com/v4/oa/access_token")
        .header("Content-Type", "application/x-www-form-urlencoded")
        .header("secret_key", secret_key)
        .body(format!(
            "refresh_token={}&app_id={}&grant_type=refresh_token",
            refresh_token, app_id
        ))
        .send()
        .await
        .map_err(|e| format!("refresh request failed: {e}"))?;

    let body: serde_json::Value = resp
        .json()
        .await
        .map_err(|e| format!("refresh response parse failed: {e}"))?;

    // Zalo returns error_code/-1 on failure
    if let Some(err) = body.get("error") {
        return Err(format!("zalo refresh error: {}", body));
    }
    if body.get("error_code").and_then(|v| v.as_i64()).unwrap_or(0) != 0 {
        return Err(format!("zalo refresh error: {}", body));
    }

    let new_token = body["access_token"]
        .as_str()
        .ok_or_else(|| format!("no access_token in refresh response: {}", body))?
        .to_string();

    // Merge new tokens into the existing config (preserve all other fields)
    let mut updated_config = current_config.clone();
    if let Some(obj) = updated_config.as_object_mut() {
        obj.insert("oa_access_token".to_string(), serde_json::json!(new_token));
        if let Some(new_rt) = body["refresh_token"].as_str() {
            obj.insert("refresh_token".to_string(), serde_json::json!(new_rt));
        }
    }

    store
        .update(
            instance_id,
            crate::store::UpdateChannelInstance {
                name: None,
                enabled: None,
                config: Some(updated_config),
            },
        )
        .await
        .map_err(|e| format!("failed to save refreshed token: {e}"))?;

    tracing::info!("zalo_oa: token refreshed successfully for instance {instance_id}");
    Ok(new_token)
}

/// Webhook handler for inbound platform events.
async fn webhook_handler(
    Path(channel): Path<String>,
    State(state): State<Arc<AppState>>,
    body: String,
) -> Result<Json<serde_json::Value>, (StatusCode, String)> {
    state
        .gateway
        .handle_webhook(&channel, &body)
        .await
        .map_err(|e| (StatusCode::BAD_REQUEST, e.to_string()))?;

    Ok(Json(serde_json::json!({ "ok": true })))
}
