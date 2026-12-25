#[derive(Clone, Debug)]
pub struct Image {
    pub path: String,
    pub size_bytes: u64,
    pub isohybrid_valid: bool,
}

#[derive(Clone, Debug)]
pub struct Drive {
    pub identifier: String,
    pub name: String,
    pub size_bytes: u64,
    pub is_removable: bool,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum JobState {
    AwaitingConfirmation,
    InProgress,
    Succeeded,
    Failed,
}

#[derive(Clone, Debug)]
pub struct Job {
    pub image: Image,
    pub target: Drive,
    pub state: JobState,
    pub bytes_written: u64,
    pub total_bytes: u64,
    pub progress_updated_at: std::time::Instant,
}

#[derive(Clone, Debug)]
pub struct Result {
    pub state: JobState,
    pub message: String,
    pub target_unusable: bool,
}
