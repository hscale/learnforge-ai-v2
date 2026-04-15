//! Admin API handlers for channel instance CRUD.

use std::sync::Arc;

use axum::{
    body::Body,
    extract::{Json, Path, Query, State},
    http::{Request, StatusCode},
    middleware::Next,
    response::{IntoResponse, Response},
};
use serde::{Deserialize, Serialize};
use tracing::{info, warn};
use uuid::Uuid;

use super::AdminState;
use crate::store::{CreateChannelInstance, UpdateChannelInstance};

/// Auth middleware: checks `Authorization: Bearer <token>` against AdminState.auth_token.
/// If auth_token is None, all requests are allowed.
pub async fn auth_middleware(
    State(state): State<Arc<AdminState>>,
    req: Request<Body>,
    next: Next,
) -> Result<Response, StatusCode> {
    if let Some(ref expected_token) = state.auth_token {
        let auth_header = req
            .headers()
            .get("authorization")
            .and_then(|v| v.to_str().ok());

        match auth_header {
            Some(header) if header.starts_with("Bearer ") => {
                let token = &header[7..];
                if token != expected_token {
                    return Err(StatusCode::UNAUTHORIZED);
                }
            }
            _ => return Err(StatusCode::UNAUTHORIZED),
        }
    }

    Ok(next.run(req).await)
}

/// Error response body.
#[derive(Serialize)]
pub struct ErrorResponse {
    error: String,
}

fn json_error(status: StatusCode, message: impl Into<String>) -> (StatusCode, Json<ErrorResponse>) {
    (
        status,
        Json(ErrorResponse {
            error: message.into(),
        }),
    )
}

/// Query params for list_channels.
#[derive(Deserialize)]
pub struct ListQuery {
    pub tenant_id: Option<String>,
}

/// POST /admin/channels — create a new channel instance.
pub async fn create_channel(
    State(state): State<Arc<AdminState>>,
    Json(params): Json<CreateChannelInstance>,
) -> Result<impl IntoResponse, (StatusCode, Json<ErrorResponse>)> {
    // Validate required fields
    if params.tenant_id.is_empty() {
        return Err(json_error(
            StatusCode::BAD_REQUEST,
            "tenant_id is required",
        ));
    }
    if params.channel_type.is_empty() {
        return Err(json_error(
            StatusCode::BAD_REQUEST,
            "channel_type is required",
        ));
    }
    if params.name.is_empty() {
        return Err(json_error(StatusCode::BAD_REQUEST, "name is required"));
    }

    // Validate required fields per channel_type
    let config = &params.config;
    match params.channel_type.as_str() {
        "telegram" => {
            if config.get("token").and_then(|v| v.as_str()).unwrap_or("").is_empty() {
                return Err(json_error(
                    StatusCode::BAD_REQUEST,
                    "telegram requires config.token",
                ));
            }
        }
        "discord" => {
            if config.get("token").and_then(|v| v.as_str()).unwrap_or("").is_empty() {
                return Err(json_error(
                    StatusCode::BAD_REQUEST,
                    "discord requires config.token",
                ));
            }
        }
        "slack" => {
            if config.get("bot_token").and_then(|v| v.as_str()).unwrap_or("").is_empty() {
                return Err(json_error(
                    StatusCode::BAD_REQUEST,
                    "slack requires config.bot_token",
                ));
            }
        }
        "webhook" => {
            // Webhook has no required config fields
        }
        _ => {
            // Allow unknown types — they just won't have validation
        }
    }

    // Check for duplicate tokens
    if let Some(token) = config.get("token").and_then(|v| v.as_str()) {
        if !token.is_empty() {
            match state.store.get_by_token(token).await {
                Ok(Some(_)) => {
                    return Err(json_error(
                        StatusCode::CONFLICT,
                        "a channel with this token already exists",
                    ));
                }
                Ok(None) => {}
                Err(e) => {
                    warn!(error = %e, "failed to check for duplicate token");
                }
            }
        }
    }

    let instance = state.store.create(params).await.map_err(|e| {
        json_error(
            StatusCode::INTERNAL_SERVER_ERROR,
            format!("failed to create channel: {e}"),
        )
    })?;

    // Trigger gateway hot-reload
    info!(id = %instance.id, "channel created, triggering reload");
    state.gateway.reload_channels(state.store.as_ref()).await;

    Ok((StatusCode::CREATED, Json(instance)))
}

/// GET /admin/channels?tenant_id=X — list channel instances.
pub async fn list_channels(
    State(state): State<Arc<AdminState>>,
    Query(query): Query<ListQuery>,
) -> Result<Json<Vec<crate::store::ChannelInstance>>, (StatusCode, Json<ErrorResponse>)> {
    let instances = if let Some(ref tenant_id) = query.tenant_id {
        state.store.list_by_tenant(tenant_id).await
    } else {
        state.store.list_enabled().await
    };

    instances
        .map(Json)
        .map_err(|e| json_error(StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))
}

/// GET /admin/channels/{id} — get a single channel instance.
pub async fn get_channel(
    State(state): State<Arc<AdminState>>,
    Path(id): Path<Uuid>,
) -> Result<Json<crate::store::ChannelInstance>, (StatusCode, Json<ErrorResponse>)> {
    match state.store.get(id).await {
        Ok(Some(instance)) => Ok(Json(instance)),
        Ok(None) => Err(json_error(StatusCode::NOT_FOUND, "channel not found")),
        Err(e) => Err(json_error(
            StatusCode::INTERNAL_SERVER_ERROR,
            e.to_string(),
        )),
    }
}

/// PUT /admin/channels/{id} — update a channel instance.
pub async fn update_channel(
    State(state): State<Arc<AdminState>>,
    Path(id): Path<Uuid>,
    Json(params): Json<UpdateChannelInstance>,
) -> Result<Json<crate::store::ChannelInstance>, (StatusCode, Json<ErrorResponse>)> {
    match state.store.update(id, params).await {
        Ok(Some(instance)) => {
            info!(id = %instance.id, "channel updated, triggering reload");
            state.gateway.reload_channels(state.store.as_ref()).await;
            Ok(Json(instance))
        }
        Ok(None) => Err(json_error(StatusCode::NOT_FOUND, "channel not found")),
        Err(e) => Err(json_error(
            StatusCode::INTERNAL_SERVER_ERROR,
            e.to_string(),
        )),
    }
}

/// DELETE /admin/channels/{id} — delete a channel instance.
pub async fn delete_channel(
    State(state): State<Arc<AdminState>>,
    Path(id): Path<Uuid>,
) -> Result<Json<serde_json::Value>, (StatusCode, Json<ErrorResponse>)> {
    // Stop the channel listener before deleting
    state.gateway.stop_channel(id).await;

    match state.store.delete(id).await {
        Ok(true) => {
            info!(id = %id, "channel deleted, triggering reload");
            state.gateway.reload_channels(state.store.as_ref()).await;
            Ok(Json(serde_json::json!({ "deleted": true })))
        }
        Ok(false) => Err(json_error(StatusCode::NOT_FOUND, "channel not found")),
        Err(e) => Err(json_error(
            StatusCode::INTERNAL_SERVER_ERROR,
            e.to_string(),
        )),
    }
}

/// GET /admin/channels/{id}/health — return health status for a channel instance.
pub async fn health_check(
    State(state): State<Arc<AdminState>>,
    Path(id): Path<Uuid>,
) -> Result<Json<serde_json::Value>, (StatusCode, Json<ErrorResponse>)> {
    match state.store.get(id).await {
        Ok(Some(instance)) => Ok(Json(serde_json::json!({
            "id": instance.id,
            "health_status": instance.health_status,
            "health_message": instance.health_message,
            "last_health_check": instance.last_health_check,
        }))),
        Ok(None) => Err(json_error(StatusCode::NOT_FOUND, "channel not found")),
        Err(e) => Err(json_error(
            StatusCode::INTERNAL_SERVER_ERROR,
            e.to_string(),
        )),
    }
}

/// GET /admin/zalo-personal/contacts/:instance_id — fetch Zalo friends/contacts.
pub async fn zalo_contacts(
    State(state): State<Arc<AdminState>>,
    Path(instance_id): Path<Uuid>,
) -> Result<Json<Vec<crate::channels::zalo_protocol::contacts::FriendInfo>>, (StatusCode, Json<ErrorResponse>)> {
    // Look up channel instance
    let instance = match state.store.get(instance_id).await {
        Ok(Some(inst)) => inst,
        Ok(None) => return Err(json_error(StatusCode::NOT_FOUND, "channel instance not found")),
        Err(e) => return Err(json_error(StatusCode::INTERNAL_SERVER_ERROR, e.to_string())),
    };

    if instance.channel_type != "zalo_personal" {
        return Err(json_error(
            StatusCode::BAD_REQUEST,
            "channel instance is not zalo_personal",
        ));
    }

    // Parse credentials from instance config
    let creds: crate::channels::zalo_auth::ZaloCredentials =
        serde_json::from_value(instance.config.clone()).map_err(|e| {
            json_error(
                StatusCode::BAD_REQUEST,
                format!("invalid zalo credentials in channel config: {e}"),
            )
        })?;

    // Build protocol credentials and create a session
    let proto_cookies: Vec<crate::channels::zalo_protocol::config::Cookie> = creds
        .cookies
        .iter()
        .map(|c| crate::channels::zalo_protocol::config::Cookie {
            name: c.name.clone(),
            value: c.value.clone(),
            domain: c.domain.clone(),
            path: "/".to_string(),
            secure: true,
            http_only: true,
            host_only: false,
            session: false,
            expiration_date: 0.0,
            same_site: crate::channels::zalo_protocol::config::SameSite::Default,
            store_id: None,
        })
        .collect();

    let proto_creds = crate::channels::zalo_protocol::config::Credentials {
        imei: creds.imei.clone(),
        user_agent: creds.user_agent.clone(),
        cookie: Some(crate::channels::zalo_protocol::config::CookieUnion::Array(
            proto_cookies,
        )),
        language: Some("vi".to_string()),
    };

    let mut session = crate::channels::zalo_protocol::config::Session::new();
    crate::channels::zalo_protocol::auth::login_with_credentials(&mut session, &proto_creds)
        .await
        .map_err(|e| {
            json_error(
                StatusCode::BAD_GATEWAY,
                format!("zalo login failed: {e}"),
            )
        })?;

    // Fetch friends
    let friends = crate::channels::zalo_protocol::contacts::fetch_friends(&session)
        .await
        .map_err(|e| {
            json_error(
                StatusCode::BAD_GATEWAY,
                format!("failed to fetch contacts: {e}"),
            )
        })?;

    info!(instance_id = %instance_id, count = friends.len(), "zalo contacts fetched");
    Ok(Json(friends))
}

/// Channel type descriptor for the /admin/channel-types endpoint.
#[derive(Serialize)]
pub struct ChannelTypeInfo {
    channel_type: &'static str,
    display_name: &'static str,
    required_config: Vec<&'static str>,
    optional_config: Vec<&'static str>,
}

// ─── Zalo Personal QR Auth ───────────────────────────────

/// POST /admin/zalo-personal/qr-start — start a new QR auth session.
pub async fn zalo_qr_start(
    State(state): State<Arc<AdminState>>,
) -> Result<Json<crate::channels::zalo_auth::QRAuthSession>, (StatusCode, Json<ErrorResponse>)> {
    match state.zalo_auth.start_qr_auth().await {
        Ok(session) => {
            info!(session_id = %session.session_id, "zalo QR auth session started");
            Ok(Json(session))
        }
        Err(e) => {
            warn!(error = %e, "zalo QR auth start failed");
            Err(json_error(
                StatusCode::INTERNAL_SERVER_ERROR,
                format!("failed to start QR auth: {e}"),
            ))
        }
    }
}

/// POST /admin/zalo-personal/qr-poll/{session_id} — poll QR auth status.
pub async fn zalo_qr_poll(
    State(state): State<Arc<AdminState>>,
    Path(session_id): Path<String>,
) -> Result<Json<crate::channels::zalo_auth::QRAuthSession>, (StatusCode, Json<ErrorResponse>)> {
    match state.zalo_auth.poll_status(&session_id).await {
        Ok(session) => Ok(Json(session)),
        Err(e) => {
            warn!(session_id = %session_id, error = %e, "zalo QR poll failed");
            Err(json_error(
                StatusCode::INTERNAL_SERVER_ERROR,
                format!("poll failed: {e}"),
            ))
        }
    }
}

/// GET /admin/channel-types — return supported channel types with required/optional fields.
pub async fn channel_types() -> Json<Vec<ChannelTypeInfo>> {
    Json(vec![
        ChannelTypeInfo {
            channel_type: "telegram",
            display_name: "Telegram",
            required_config: vec!["token"],
            optional_config: vec!["allowed_senders", "mention_only"],
        },
        ChannelTypeInfo {
            channel_type: "discord",
            display_name: "Discord",
            required_config: vec!["token"],
            optional_config: vec!["allowed_channels", "mention_only"],
        },
        ChannelTypeInfo {
            channel_type: "slack",
            display_name: "Slack",
            required_config: vec!["bot_token"],
            optional_config: vec!["app_token", "allowed_channels", "signing_secret"],
        },
        ChannelTypeInfo {
            channel_type: "webhook",
            display_name: "Webhook",
            required_config: vec![],
            optional_config: vec!["webhook_secret", "callback_url"],
        },
        ChannelTypeInfo {
            channel_type: "whatsapp",
            display_name: "WhatsApp",
            required_config: vec!["token", "phone_number_id"],
            optional_config: vec!["verify_token", "webhook_secret"],
        },
        ChannelTypeInfo {
            channel_type: "email",
            display_name: "Email (IMAP/SMTP)",
            required_config: vec!["smtp_host", "smtp_user", "smtp_password", "imap_host"],
            optional_config: vec!["smtp_port", "imap_port", "from_address"],
        },
        // Asia-Pacific
        ChannelTypeInfo {
            channel_type: "zalo_oa",
            display_name: "Zalo OA (Official Account)",
            required_config: vec!["oa_access_token", "app_id"],
            optional_config: vec!["oa_secret_key", "webhook_secret"],
        },
        ChannelTypeInfo {
            channel_type: "zalo_zns",
            display_name: "Zalo ZNS (Notification Service)",
            required_config: vec!["app_id", "secret_key", "access_token"],
            optional_config: vec!["template_id"],
        },
        ChannelTypeInfo {
            channel_type: "zalo_personal",
            display_name: "Zalo Personal",
            required_config: vec![],
            optional_config: vec!["credentials_json"],
        },
        ChannelTypeInfo {
            channel_type: "lark",
            display_name: "Lark / Feishu",
            required_config: vec!["app_id", "app_secret"],
            optional_config: vec!["encrypt_key", "verification_token"],
        },
        ChannelTypeInfo {
            channel_type: "dingtalk",
            display_name: "DingTalk",
            required_config: vec!["app_key", "app_secret"],
            optional_config: vec!["robot_code", "webhook_token"],
        },
        ChannelTypeInfo {
            channel_type: "wecom",
            display_name: "WeCom",
            required_config: vec!["corp_id", "agent_id", "secret"],
            optional_config: vec!["token", "encoding_aes_key"],
        },
        ChannelTypeInfo {
            channel_type: "qq",
            display_name: "QQ",
            required_config: vec!["app_id", "token"],
            optional_config: vec!["app_secret"],
        },
        // Social
        ChannelTypeInfo {
            channel_type: "twitter",
            display_name: "Twitter / X",
            required_config: vec!["api_key", "api_secret", "access_token", "access_secret"],
            optional_config: vec![],
        },
        ChannelTypeInfo {
            channel_type: "bluesky",
            display_name: "Bluesky",
            required_config: vec!["handle", "password"],
            optional_config: vec!["pds_url"],
        },
        ChannelTypeInfo {
            channel_type: "reddit",
            display_name: "Reddit",
            required_config: vec!["client_id", "client_secret", "username", "password"],
            optional_config: vec!["subreddit"],
        },
        // Collaboration
        ChannelTypeInfo {
            channel_type: "mattermost",
            display_name: "Mattermost",
            required_config: vec!["server_url", "token"],
            optional_config: vec!["channel_id", "team_id"],
        },
        ChannelTypeInfo {
            channel_type: "nextcloud_talk",
            display_name: "Nextcloud Talk",
            required_config: vec!["server_url", "username", "password"],
            optional_config: vec!["room_token"],
        },
        ChannelTypeInfo {
            channel_type: "matrix",
            display_name: "Matrix / Element",
            required_config: vec!["homeserver_url", "access_token"],
            optional_config: vec!["user_id", "room_id"],
        },
        ChannelTypeInfo {
            channel_type: "notion",
            display_name: "Notion",
            required_config: vec!["token"],
            optional_config: vec!["database_id"],
        },
        // Messaging
        ChannelTypeInfo {
            channel_type: "signal",
            display_name: "Signal",
            required_config: vec!["signal_cli_url", "phone_number"],
            optional_config: vec![],
        },
        ChannelTypeInfo {
            channel_type: "imessage",
            display_name: "iMessage",
            required_config: vec!["db_path"],
            optional_config: vec![],
        },
        // Integration
        ChannelTypeInfo {
            channel_type: "gmail_push",
            display_name: "Gmail Push",
            required_config: vec!["credentials_json"],
            optional_config: vec!["topic_name", "label_filter"],
        },
        ChannelTypeInfo {
            channel_type: "mqtt",
            display_name: "MQTT",
            required_config: vec!["broker_url", "topic"],
            optional_config: vec!["username", "password", "client_id"],
        },
        ChannelTypeInfo {
            channel_type: "nostr",
            display_name: "Nostr",
            required_config: vec!["private_key"],
            optional_config: vec!["relay_urls"],
        },
        ChannelTypeInfo {
            channel_type: "wati",
            display_name: "Wati",
            required_config: vec!["api_url", "token"],
            optional_config: vec![],
        },
        ChannelTypeInfo {
            channel_type: "linq",
            display_name: "Linq",
            required_config: vec!["api_key"],
            optional_config: vec![],
        },
        ChannelTypeInfo {
            channel_type: "mochat",
            display_name: "MoChat",
            required_config: vec!["api_url", "token"],
            optional_config: vec![],
        },
    ])
}

// ─── Zalo OA Followers ─────────────────────────────────

/// Query params for paginated endpoints.
#[derive(Debug, Deserialize)]
pub struct PaginationQuery {
    #[serde(default)]
    offset: Option<u64>,
    #[serde(default)]
    count: Option<u64>,
}

/// GET /admin/zalo-oa/followers/:instance_id?offset=0&count=50 — get OA followers list.
pub async fn zalo_oa_followers(
    State(state): State<Arc<AdminState>>,
    Path(instance_id): Path<String>,
    Query(pagination): Query<PaginationQuery>,
) -> Result<Json<serde_json::Value>, (StatusCode, Json<ErrorResponse>)> {
    let id: uuid::Uuid = instance_id.parse()
        .map_err(|_| json_error(StatusCode::BAD_REQUEST, "invalid instance ID".to_string()))?;

    let inst = state.store.get(id).await
        .map_err(|e| json_error(StatusCode::INTERNAL_SERVER_ERROR, format!("store error: {e}")))?
        .ok_or_else(|| json_error(StatusCode::NOT_FOUND, "channel instance not found".to_string()))?;

    if inst.channel_type != "zalo_oa" {
        return Err(json_error(StatusCode::BAD_REQUEST, "not a zalo_oa channel".to_string()));
    }

    let token = inst.config.get("oa_access_token")
        .and_then(|v| v.as_str())
        .unwrap_or("");

    if token.is_empty() {
        return Err(json_error(StatusCode::BAD_REQUEST, "oa_access_token not configured".to_string()));
    }

    // Call Zalo OA v3 user/getlist API with pagination
    let offset = pagination.offset.unwrap_or(0);
    let count = pagination.count.unwrap_or(50).min(50); // Zalo max 50 per page
    let data_param = format!(r#"{{"offset":{},"count":{}}}"#, offset, count);

    let client = reqwest::Client::new();
    let resp = client.get("https://openapi.zalo.me/v3.0/oa/user/getlist")
        .header("access_token", token)
        .query(&[("data", data_param.as_str())])
        .send()
        .await
        .map_err(|e| json_error(StatusCode::BAD_GATEWAY, format!("zalo api error: {e}")))?;

    let body: serde_json::Value = resp.json().await
        .map_err(|e| json_error(StatusCode::BAD_GATEWAY, format!("parse error: {e}")))?;

    // Enrich with user profiles (fetch details for each user_id)
    let users = body.get("data")
        .and_then(|d| d.get("users"))
        .and_then(|u| u.as_array())
        .cloned()
        .unwrap_or_default();

    let total = body.get("data")
        .and_then(|d| d.get("total"))
        .and_then(|t| t.as_u64())
        .unwrap_or(0);

    // Fetch profile for each user in this page
    let mut enriched = Vec::new();
    for user in users.iter() {
        let user_id = match user.get("user_id").and_then(|v| v.as_str()) {
            Some(id) => id,
            None => continue,
        };

        let data_param = format!(r#"{{"user_id":"{}"}}"#, user_id);
        let profile_resp = client.get("https://openapi.zalo.me/v3.0/oa/user/detail")
            .header("access_token", token)
            .query(&[("data", data_param.as_str())])
            .send()
            .await;

        match profile_resp {
            Ok(r) => {
                if let Ok(profile) = r.json::<serde_json::Value>().await {
                    let data = profile.get("data").cloned().unwrap_or(serde_json::json!({}));
                    enriched.push(serde_json::json!({
                        "user_id": user_id,
                        "display_name": data.get("display_name").and_then(|v| v.as_str()).unwrap_or(""),
                        "avatar": data.get("avatar").and_then(|v| v.as_str()).unwrap_or(""),
                        "is_follower": data.get("user_is_follower").and_then(|v| v.as_bool()).unwrap_or(false),
                    }));
                } else {
                    enriched.push(serde_json::json!({"user_id": user_id}));
                }
            }
            Err(_) => {
                enriched.push(serde_json::json!({"user_id": user_id}));
            }
        }
    }

    Ok(Json(serde_json::json!({
        "total": total,
        "count": enriched.len(),
        "followers": enriched,
    })))
}
