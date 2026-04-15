//! Zalo Personal chat protocol — ported from Go (zcago, MIT license).
//!
//! This module implements the core protocol layer for Zalo Personal messaging:
//! encryption, session management, WebSocket listener, and send APIs.

pub mod auth;
pub mod crypto;
pub mod client;
pub mod config;
pub mod models;
pub mod message;
pub mod ws_listener;
pub mod send;
pub mod send_image;
pub mod send_file;
pub mod contacts;
