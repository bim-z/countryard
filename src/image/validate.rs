use std::fs::File;
use std::io::{Read, Seek, SeekFrom};
use std::path::Path;

use crate::app::model::Image;

const ISO_SIGNATURE_OFFSET: u64 = 0x8001;

pub fn validate(path: &str) -> Result<Image, String> {
    let mut file = File::open(Path::new(path))
        .map_err(|err| format!("Cannot read image {path:?}: {err}"))?;
    let size = file
        .metadata()
        .map_err(|err| format!("Cannot read image {path:?}: {err}"))?
        .len();
    if size == 0 {
        return Err("The selected image is empty".to_string());
    }

    let mut mbr = [0u8; 512];
    file.read_exact(&mut mbr)
        .map_err(|err| format!("Cannot read the start of the image: {err}"))?;
    if mbr[510] != 0x55 || mbr[511] != 0xAA {
        return Err(
            "This image is not a supported isohybrid image (missing master boot record)"
                .to_string(),
        );
    }

    let mut iso = [0u8; 5];
    file.seek(SeekFrom::Start(ISO_SIGNATURE_OFFSET))
        .and_then(|_| file.read_exact(&mut iso))
        .map_err(|err| format!("Cannot read the ISO signature: {err}"))?;
    if &iso != b"CD001" {
        return Err(
            "This image is not a supported isohybrid image (missing ISO 9660 signature)"
                .to_string(),
        );
    }

    Ok(Image {
        path: path.to_string(),
        size_bytes: size,
        isohybrid_valid: true,
    })
}
