//! Admin REST API for channel instance CRUD.

pub mod handlers;

use axum::{
    middleware,
    routing::{delete, get, post, put},
    Router,
};
use std::sync::Arc;

use crate::channels::zalo_auth::ZaloAuthManager;
use crate::store::ChannelStore;

/// Shared state for admin handlers.
pub struct AdminState {
    pub store: Arc<dyn ChannelStore>,
    pub gateway: Arc<crate::gateway::Gateway>,
    pub auth_token: Option<String>,
    pub zalo_auth: ZaloAuthManager,
}

/// Build the admin router with auth middleware.
pub fn router(state: Arc<AdminState>) -> Router {
    Router::new()
        .route("/admin/channels", get(handlers::list_channels))
        .route("/admin/channels", post(handlers::create_channel))
        .route("/admin/channels/:id", get(handlers::get_channel))
        .route("/admin/channels/:id", put(handlers::update_channel))
        .route("/admin/channels/:id", delete(handlers::delete_channel))
        .route("/admin/channels/:id/health", get(handlers::health_check))
        .route("/admin/channel-types", get(handlers::channel_types))
        .route(
            "/admin/zalo-personal/qr-start",
            post(handlers::zalo_qr_start),
        )
        .route(
            "/admin/zalo-personal/qr-poll/:session_id",
            post(handlers::zalo_qr_poll),
        )
        .route(
            "/admin/zalo-personal/contacts/:instance_id",
            get(handlers::zalo_contacts),
        )
        .route(
            "/admin/zalo-oa/followers/:instance_id",
            get(handlers::zalo_oa_followers),
        )
        .layer(middleware::from_fn_with_state(
            state.clone(),
            handlers::auth_middleware,
        ))
        .with_state(state)
}
