use std::sync::{Arc, Mutex, mpsc};
use std::thread;

use gpui::{
    App, AppContext, ClickEvent, Context, PathPromptOptions, Render, WeakEntity, div, prelude::*,
    px, rgb,
};

use crate::app::confirm;
use crate::app::error;
use crate::app::model::{Drive, Image, Job, JobState, Result};
use crate::device;
use crate::flash;
use crate::image;

#[derive(Clone, Copy, PartialEq, Eq)]
enum Screen {
    Idle,
    Confirm,
    Progress,
    Done,
}

struct Notice {
    bytes: u64,
    total: u64,
    result: Option<Result>,
    err: Option<String>,
}

pub struct MainWindow {
    weak: WeakEntity<Self>,
    image: Option<Image>,
    drives: Vec<Drive>,
    target: Option<Drive>,
    screen: Screen,
    bytes: u64,
    total: u64,
    message: String,
    error: String,
}

impl MainWindow {
    pub fn new(cx: &mut Context<Self>) -> Self {
        let weak = cx.weak_entity();
        Self {
            weak,
            image: None,
            drives: device::list().unwrap_or_default(),
            target: None,
            screen: Screen::Idle,
            bytes: 0,
            total: 0,
            message: String::new(),
            error: String::new(),
        }
    }

    fn choose_image(&mut self, cx: &mut Context<Self>) {
        let receiver = cx.prompt_for_paths(PathPromptOptions {
            files: true,
            directories: false,
            multiple: false,
            prompt: Some("Select an isohybrid image".into()),
        });
        let this = self.weak.clone();
        cx.spawn(async move |mut cx| {
            if let Ok(Some(paths)) = receiver.await {
                if let Some(path) = paths.first() {
                    let chosen = image::validate(&path.to_string_lossy());
                    let _ = this.update(&mut cx, |this, cx| {
                        match chosen {
                            Ok(img) => {
                                this.image = Some(img);
                                this.error.clear();
                            }
                            Err(err) => this.error = err,
                        }
                        cx.notify();
                    });
                }
            }
        })
        .detach();
    }

    fn select(&mut self, id: &str, cx: &mut Context<Self>) {
        self.target = self.drives.iter().find(|d| d.identifier == id).cloned();
        self.error.clear();
        self.screen = Screen::Idle;
        cx.notify();
    }

    fn confirm(&mut self, cx: &mut Context<Self>) {
        if self.image.is_none() || self.target.is_none() {
            return;
        }
        self.screen = Screen::Confirm;
        cx.notify();
    }

    fn cancel(&mut self, cx: &mut Context<Self>) {
        self.screen = Screen::Idle;
        cx.notify();
    }

    fn start(&mut self, cx: &mut Context<Self>) {
        let (Some(img), Some(drive)) = (self.image.clone(), self.target.clone()) else {
            return;
        };
        if drive.size_bytes < img.size_bytes {
            self.error = format!(
                "The target is too small: {} bytes available for a {} byte image",
                drive.size_bytes, img.size_bytes
            );
            self.screen = Screen::Idle;
            cx.notify();
            return;
        }

        let total = img.size_bytes;
        let (tx, rx) = mpsc::channel::<Notice>();
        let task = Job {
            image: img,
            target: drive,
            state: JobState::AwaitingConfirmation,
            bytes_written: 0,
            total_bytes: 0,
            progress_updated_at: std::time::Instant::now(),
        };
        thread::spawn(move || {
            let (result, err) = flash::run(task, |job| {
                let _ = tx.send(Notice {
                    bytes: job.bytes_written,
                    total: job.total_bytes,
                    result: None,
                    err: None,
                });
            });
            let _ = tx.send(Notice {
                bytes: 0,
                total: 0,
                result: Some(result),
                err,
            });
        });

        self.screen = Screen::Progress;
        self.bytes = 0;
        self.total = total;
        self.error.clear();
        cx.notify();

        let shared = Arc::new(Mutex::new(rx));
        let this = self.weak.clone();
        cx.spawn(async move |mut cx| {
            loop {
                let queue = shared.clone();
                let item = cx
                    .background_executor()
                    .spawn(async move { queue.lock().ok().and_then(|rx| rx.recv().ok()) })
                    .await;
                let Some(notice) = item else { break };
                let done = notice.result.is_some();
                let _ = this.update(&mut cx, |this, cx| {
                    this.bytes = notice.bytes;
                    if notice.total > 0 {
                        this.total = notice.total;
                    }
                    if let Some(result) = notice.result {
                        this.message = error::explain(&result, notice.err.as_deref());
                        this.screen = Screen::Done;
                    }
                    cx.notify();
                });
                if done {
                    break;
                }
            }
        })
        .detach();
    }
}

fn button(
    label: String,
    selected: bool,
    action: impl Fn(&ClickEvent, &mut gpui::Window, &mut App) + 'static,
) -> gpui::Div {
    let mut element = div()
        .px_3()
        .py_2()
        .bg(if selected { rgb(0x3b5bdb) } else { rgb(0x2a2a2a) });
    element.on_click(action);
    element.child(label)
}

impl Render for MainWindow {
    fn render(&mut self, _: &mut gpui::Window, _: &mut Context<Self>) -> impl IntoElement {
        let title = match self.screen {
            Screen::Idle => "Select an isohybrid image and a removable drive",
            Screen::Confirm => "Confirm target",
            Screen::Progress => "Flashing...",
            Screen::Done => "Result",
        };

        let image_label = match &self.image {
            Some(img) => format!(
                "Image: {} ({})",
                img.path,
                confirm::human_size(img.size_bytes)
            ),
            None => "Choose image...".to_string(),
        };
        let this = self.weak.clone();
        let mut body = div()
            .flex()
            .flex_col()
            .gap_3()
            .p_6()
            .w(px(520.))
            .h(px(480.))
            .bg(rgb(0x181818))
            .text_color(rgb(0xf5f5f5))
            .child("Countryard")
            .child(title)
            .child(button(image_label, false, move |_, _, cx| {
                let _ = this.update(cx, |this, cx| this.choose_image(cx));
            }));

        if self.drives.is_empty() {
            body = body.child("No removable drive detected. Insert an SD card or USB flash drive.");
        }
        for drive in &self.drives {
            let id = drive.identifier.clone();
            let label = format!(
                "{} ({}) - {}",
                drive.name,
                confirm::human_size(drive.size_bytes),
                drive.identifier
            );
            let selected = self.target.as_ref().is_some_and(|d| d.identifier == id);
            let this = self.weak.clone();
            body = body.child(button(label, selected, move |_, _, cx| {
                let _ = this.update(cx, |this, cx| this.select(&id, cx));
            }));
        }

        if !self.error.is_empty() {
            body = body.child(self.error.clone());
        }
        if self.screen == Screen::Idle && self.image.is_some() && self.target.is_some() {
            let this = self.weak.clone();
            body = body.child(button("Continue".to_string(), true, move |_, _, cx| {
                let _ = this.update(cx, |this, cx| this.confirm(cx));
            }));
        }
        if self.screen == Screen::Confirm {
            if let Some(target) = &self.target {
                body = body.child(confirm::describe(target));
            }
            let this = self.weak.clone();
            body = body.child(button("Cancel".to_string(), false, move |_, _, cx| {
                let _ = this.update(cx, |this, cx| this.cancel(cx));
            }));
            let this = self.weak.clone();
            body = body.child(button("Flash".to_string(), true, move |_, _, cx| {
                let _ = this.update(cx, |this, cx| this.start(cx));
            }));
        }
        if self.screen == Screen::Progress {
            let percent = if self.total > 0 {
                self.bytes as f64 * 100.0 / self.total as f64
            } else {
                0.0
            };
            body = body.child(format!("Flashing: {percent:.1}%"));
        }
        if !self.message.is_empty() {
            body = body.child(self.message.clone());
        }
        body
    }
}
