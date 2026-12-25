use std::fs::File;
use std::io::{Read, Write};
use std::time::{Duration, Instant};

use crate::app::model::{Job, JobState, Result};

const CHUNK: usize = 1024 * 1024;

pub fn run<F>(mut job: Job, mut on_progress: F) -> (Result, Option<String>)
where
    F: FnMut(&Job),
{
    if job.state != JobState::AwaitingConfirmation {
        return (
            Result {
                state: JobState::Failed,
                message: "This flash was not confirmed".to_string(),
                target_unusable: false,
            },
            None,
        );
    }
    if !job.image.isohybrid_valid || job.image.size_bytes == 0 {
        return (
            Result {
                state: JobState::Failed,
                message: "The image is not a valid isohybrid image".to_string(),
                target_unusable: false,
            },
            None,
        );
    }
    if !job.target.is_removable || job.target.identifier.is_empty() {
        return (
            Result {
                state: JobState::Failed,
                message: "No removable target was selected".to_string(),
                target_unusable: false,
            },
            None,
        );
    }
    if job.target.size_bytes < job.image.size_bytes {
        return (
            Result {
                state: JobState::Failed,
                message: format!(
                    "The target is too small: {} bytes available for a {} byte image",
                    job.target.size_bytes, job.image.size_bytes
                ),
                target_unusable: false,
            },
            None,
        );
    }

    let mut source = match File::open(&job.image.path) {
        Ok(file) => file,
        Err(err) => return (failed(format!("Cannot read the image: {err}"), false), None),
    };
    let mut target = match open_target(&job.target.identifier) {
        Ok(file) => file,
        Err(err) => return (failed("Cannot open the target device".to_string(), false), Some(err)),
    };

    job.state = JobState::InProgress;
    job.total_bytes = job.image.size_bytes;
    job.bytes_written = 0;
    job.progress_updated_at = Instant::now();
    on_progress(&job);

    let mut buffer = vec![0u8; CHUNK];
    loop {
        let count = match source.read(&mut buffer) {
            Ok(0) => break,
            Ok(count) => count,
            Err(err) => return (failed("Reading the image failed".to_string(), true), Some(err.to_string())),
        };
        if let Err(err) = target.write_all(&buffer[..count]) {
            return (failed("Writing to the target failed".to_string(), true), Some(err.to_string()));
        }
        job.bytes_written += count as u64;
        if job.progress_updated_at.elapsed() >= Duration::from_secs(2)
            || job.bytes_written >= job.total_bytes
        {
            job.progress_updated_at = Instant::now();
            on_progress(&job);
        }
    }
    if let Err(err) = target.sync_all() {
        return (failed("Finishing the write failed".to_string(), true), Some(err.to_string()));
    }

    job.state = JobState::Succeeded;
    (
        Result {
            state: JobState::Succeeded,
            message: "Flash complete. It is safe to remove the target.".to_string(),
            target_unusable: false,
        },
        None,
    )
}

fn failed(message: String, target_unusable: bool) -> Result {
    Result {
        state: JobState::Failed,
        message,
        target_unusable,
    }
}

#[cfg(unix)]
fn open_target(identifier: &str) -> Result<TargetDevice, String> {
    use std::ffi::CString;

    let path = CString::new(identifier).map_err(|err| err.to_string())?;
    let fd = unsafe { libc::open(path.as_ptr(), libc::O_WRONLY) };
    if fd < 0 {
        return Err(std::io::Error::last_os_error().to_string());
    }
    Ok(TargetDevice(fd))
}

#[cfg(unix)]
struct TargetDevice(i32);

#[cfg(unix)]
impl Write for TargetDevice {
    fn write(&mut self, buf: &[u8]) -> std::io::Result<usize> {
        let written = unsafe { libc::write(self.0, buf.as_ptr() as *const libc::c_void, buf.len()) };
        if written < 0 {
            Err(std::io::Error::last_os_error())
        } else {
            Ok(written as usize)
        }
    }

    fn flush(&mut self) -> std::io::Result<()> {
        Ok(())
    }
}

#[cfg(unix)]
impl TargetDevice {
    fn sync_all(&self) -> std::io::Result<()> {
        if unsafe { libc::fsync(self.0) } < 0 {
            Err(std::io::Error::last_os_error())
        } else {
            Ok(())
        }
    }
}

#[cfg(unix)]
impl Drop for TargetDevice {
    fn drop(&mut self) {
        unsafe {
            libc::close(self.0);
        }
    }
}

#[cfg(not(unix))]
fn open_target(identifier: &str) -> Result<File, String> {
    File::options()
        .write(true)
        .open(identifier)
        .map_err(|err| err.to_string())
}
