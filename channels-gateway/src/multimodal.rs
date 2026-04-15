#![allow(unused, dead_code)]

use crate::compat::providers::ChatMessage;

/// Count `[IMAGE:...]` markers in a list of chat messages.
pub fn count_image_markers(messages: &[ChatMessage]) -> usize {
    let re = regex::Regex::new(r"\[IMAGE:[^\]]*\]").unwrap();
    messages.iter().map(|m| re.find_iter(&m.content).count()).sum()
}
