//! channels-gateway — standalone messaging channel gateway for OpenClaw.
//!
//! Bridges messaging platforms (Telegram, Discord, Slack, etc.) to the
//! OpenClaw agent service via SaaS-Core.

#![allow(unused, dead_code, unused_imports, unreachable_code)]

mod admin;
mod channels;
mod config;
mod debounce;
mod gateway;
mod server;
mod store;
mod tenant;
mod traits;
mod types;
mod compat;
mod multimodal;

use std::sync::Arc;

use clap::Parser;
use tracing::info;

use crate::channels::telegram::TelegramChannel;
use crate::config::GatewayConfig;
use crate::gateway::Gateway;
use crate::server::AppState;

/// Wait for a SIGINT / Ctrl-C signal for graceful shutdown.
async fn shutdown_signal() {
    tokio::signal::ctrl_c()
        .await
        .expect("failed to install Ctrl-C handler");
    info!("shutdown signal received");
}

#[derive(Parser)]
#[command(name = "channels-gateway", about = "OpenClaw messaging channel gateway")]
struct Cli {
    /// Path to config file.
    #[arg(short, long, default_value = "channels-gateway.toml")]
    config: String,
}

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    // Initialize tracing
    tracing_subscriber::fmt()
        .with_env_filter(
            tracing_subscriber::EnvFilter::try_from_default_env()
                .unwrap_or_else(|_| "channels_gateway=info".into()),
        )
        .init();

    let cli = Cli::parse();

    // Load config
    let config = if std::path::Path::new(&cli.config).exists() {
        GatewayConfig::load(&cli.config)?
    } else {
        info!("no config file found, using defaults");
        GatewayConfig::default()
    };

    let listen_addr = format!("{}:{}", config.listen, config.port);
    let gateway = Arc::new(Gateway::new(config.clone()));

    if config.config_mode == "database" {
        // ── Database mode (multi-tenant SaaS) ──────────────────────────
        let database_url = config
            .database_url
            .as_deref()
            .ok_or_else(|| anyhow::anyhow!("database_url is required when config_mode = \"database\""))?;

        // Connect to PostgreSQL
        let pool = sqlx::postgres::PgPoolOptions::new()
            .max_connections(10)
            .connect(database_url)
            .await?;

        // Run migrations
        let pg_store = store::postgres::PgChannelStore::new(pool);
        pg_store.migrate().await?;

        // Wrap in CachedStore
        let cached_store = Arc::new(store::memory::CachedStore::new(Arc::new(pg_store)));

        // Initial cache load
        cached_store.refresh().await?;

        // Spawn background refresh task
        let _refresh_handle = cached_store.spawn_refresh_task();

        // Load all enabled channels from DB
        gateway.reload_channels(cached_store.as_ref()).await;

        // Create admin state and router
        let admin_state = Arc::new(admin::AdminState {
            store: cached_store.clone(),
            gateway: Arc::clone(&gateway),
            auth_token: config.admin_auth_token.clone(),
            zalo_auth: channels::zalo_auth::ZaloAuthManager::new(),
        });
        let admin_router = admin::router(admin_state);

        // Start channel listeners
        let rx = gateway.start_listeners().await;

        // Start message processing loop in background
        let gateway_loop = Arc::clone(&gateway);
        tokio::spawn(async move {
            gateway_loop.run(rx).await;
        });

        // Start HTTP server with admin routes + store for on-demand sends
        let app_state = Arc::new(AppState {
            gateway: Arc::clone(&gateway),
            store: Some(cached_store.clone()),
        });
        let app = server::router(app_state, Some(admin_router));

        info!(addr = %listen_addr, mode = "database", "channels-gateway starting");
        let listener = tokio::net::TcpListener::bind(&listen_addr).await?;
        axum::serve(listener, app)
            .with_graceful_shutdown(shutdown_signal())
            .await?;
    } else {
        // ── File mode (static TOML config) ─────────────────────────────
        // Register enabled channels
        for (name, channel_config) in &config.channels {
            if !channel_config.enabled {
                continue;
            }

            match name.as_str() {
                "telegram" => {
                    let _token = channel_config.token.clone().unwrap_or_default();
                    let _allowed = channel_config.allowed_senders.clone();
                    let _mention_only = channel_config.extra.get("mention_only")
                        .and_then(|v| v.as_bool())
                        .unwrap_or(false);
                    // TODO: Bridge TelegramChannel (channels::traits::Channel) to
                    // gateway traits::Channel via adapter.
                    tracing::info!(channel = "telegram", "telegram channel configured (adapter pending)");
                }
                other => {
                    tracing::warn!(channel = other, "unknown channel type, skipping");
                }
            }
        }

        // Start channel listeners
        let rx = gateway.start_listeners().await;

        // Start message processing loop in background
        let gateway_loop = Arc::clone(&gateway);
        tokio::spawn(async move {
            gateway_loop.run(rx).await;
        });

        // Create admin routes with in-memory store for file mode
        let mem_store: Arc<dyn store::ChannelStore> = Arc::new(store::inmemory::InMemoryStore::new());
        let admin_state = Arc::new(admin::AdminState {
            store: mem_store.clone(),
            gateway: Arc::clone(&gateway),
            auth_token: config.admin_auth_token.clone(),
            zalo_auth: channels::zalo_auth::ZaloAuthManager::new(),
        });
        let admin_router = admin::router(admin_state);

        let app_state = Arc::new(AppState {
            gateway: Arc::clone(&gateway),
            store: Some(mem_store),
        });
        let app = server::router(app_state, Some(admin_router));

        info!(addr = %listen_addr, mode = "file", "channels-gateway starting");
        let listener = tokio::net::TcpListener::bind(&listen_addr).await?;
        axum::serve(listener, app)
            .with_graceful_shutdown(shutdown_signal())
            .await?;
    }

    Ok(())
}
