use crate::app::model::Result;

pub fn explain(result: &Result, err: Option<&str>) -> String {
    let mut lines = Vec::new();
    if !result.message.is_empty() {
        lines.push(result.message.clone());
    }
    if let Some(text) = err {
        if text.contains("permission denied") || text.contains("Access is denied") {
            lines.push(
                "Permission denied. Run with the rights needed to write to this device, then try again."
                    .to_string(),
            );
        } else if text.contains("no such file") || text.contains("device or resource busy") {
            lines.push(
                "The target is no longer available. Check that it is connected, then try again."
                    .to_string(),
            );
        } else {
            lines.push(text.to_string());
        }
    }
    if result.target_unusable {
        lines.push("The target may be unusable and must be flashed again before use.".to_string());
    }
    lines.join(" ")
}
