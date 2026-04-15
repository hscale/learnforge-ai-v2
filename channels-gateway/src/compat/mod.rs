//! Compatibility layer — stub types replacing OpenClaw runtime dependencies.
//!
//! Channel adapters were copied from OpenClaw and reference `crate::config`,
//! `crate::providers`, `crate::memory`, etc. This module provides minimal
//! implementations so the channels compile standalone.

#![allow(unused, dead_code)]

pub mod config;
pub mod providers;
pub mod memory;
pub mod security;
pub mod observability;
pub mod agent;
pub mod sop;
pub mod approval;
pub mod identity;
pub mod tools;
pub mod runtime;
pub mod util;
