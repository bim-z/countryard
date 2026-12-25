use crate::app::model::Drive;

pub fn describe(target: &Drive) -> String {
    format!(
        "Target: {} ({})\nDevice: {}\n\nThis will erase everything on the target.",
        target.name, human_size(target.size_bytes), target.identifier
    )
}

pub fn human_size(bytes: u64) -> String {
    const UNITS: [&str; 4] = ["B", "KB", "MB", "GB"];
    let mut value = bytes as f64;
    let mut unit = 0;
    while value >= 1024.0 && unit + 1 < UNITS.len() {
        value /= 1024.0;
        unit += 1;
    }
    format!("{value:.1} {}", UNITS[unit])
}
