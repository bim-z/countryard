use crate::app::model::Drive;

pub fn list() -> Result<Vec<Drive>, String> {
    list_platform()
}

#[cfg(target_os = "linux")]
fn list_platform() -> Result<Vec<Drive>, String> {
    use std::fs;

    let entries = fs::read_dir("/sys/block").map_err(|err| format!("Cannot list drives: {err}"))?;
    let mut drives = Vec::new();
    for entry in entries.flatten() {
        let base = entry.path();
        let Ok(removable) = fs::read_to_string(base.join("removable")) else {
            continue;
        };
        if removable.trim() != "1" {
            continue;
        }
        let Ok(size) = fs::read_to_string(base.join("size")) else {
            continue;
        };
        let Ok(sectors) = size.trim().parse::<u64>() else {
            continue;
        };
        if sectors == 0 {
            continue;
        }
        let name = entry.file_name().to_string_lossy().into_owned();
        let model = fs::read_to_string(base.join("device/model"))
            .ok()
            .map(|text| text.trim().to_string())
            .filter(|text| !text.is_empty())
            .unwrap_or_else(|| name.clone());
        drives.push(Drive {
            identifier: format!("/dev/{name}"),
            name: model,
            size_bytes: sectors * 512,
            is_removable: true,
        });
    }
    Ok(drives)
}

#[cfg(target_os = "macos")]
fn list_platform() -> Result<Vec<Drive>, String> {
    use std::process::Command;

    let output = Command::new("diskutil")
        .args(["list", "-plist"])
        .output()
        .map_err(|err| format!("Cannot list drives: {err}"))?;
    let text = String::from_utf8_lossy(&output.stdout);
    let mut drives = Vec::new();
    let mut lines = text.lines();
    while let Some(line) = lines.next() {
        if !line.contains("<key>Internal</key>") {
            continue;
        }
        let Some(next) = lines.next() else { break };
        if !next.contains("<false/>") {
            continue;
        }
        let mut id = None;
        let mut size = None;
        let mut media = None;
        for item in lines.clone() {
            if item.contains("</dict>") {
                break;
            }
            if item.contains("<key>DeviceIdentifier</key>") {
                id = lines.next().map(|v| strip_tag(v, "string"));
            } else if item.contains("<key>Size</key>") {
                size = lines.next().and_then(|v| strip_tag(v, "integer").parse::<u64>().ok());
            } else if item.contains("<key>MediaName</key>") {
                media = lines.next().map(|v| strip_tag(v, "string"));
            }
        }
        let (Some(id), Some(size)) = (id, size) else { continue };
        let number = id.strip_prefix("disk").unwrap_or("");
        if number.is_empty() || !number.bytes().all(|b| b.is_ascii_digit()) {
            continue;
        }
        drives.push(Drive {
            identifier: format!("/dev/r{id}"),
            name: media.unwrap_or_else(|| id.clone()),
            size_bytes: size,
            is_removable: true,
        });
    }
    Ok(drives)
}

#[cfg(target_os = "macos")]
fn strip_tag(line: &str, tag: &str) -> String {
    let open = format!("<{tag}>");
    let close = format!("</{tag}>");
    line.trim()
        .trim_start_matches(&open)
        .trim_end_matches(&close)
        .trim()
        .to_string()
}

#[cfg(target_os = "windows")]
fn list_platform() -> Result<Vec<Drive>, String> {
    use std::process::Command;

    let command = "Get-CimInstance Win32_DiskDrive | Where-Object { $_.MediaType -eq 'Removable Media' } | ForEach-Object { \"$($_.DeviceID)|$($_.Model)|$($_.Size)\" }";
    let output = Command::new("powershell")
        .args(["-NoProfile", "-Command", command])
        .output()
        .map_err(|err| format!("Cannot list drives: {err}"))?;
    let text = String::from_utf8_lossy(&output.stdout);
    let mut drives = Vec::new();
    for line in text.lines() {
        let mut parts = line.splitn(3, '|');
        let (Some(id), Some(model), Some(size)) = (parts.next(), parts.next(), parts.next()) else {
            continue;
        };
        let Ok(size_bytes) = size.trim().parse::<u64>() else {
            continue;
        };
        drives.push(Drive {
            identifier: id.trim().to_string(),
            name: model.trim().to_string(),
            size_bytes,
            is_removable: true,
        });
    }
    Ok(drives)
}
