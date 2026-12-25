pub mod confirm;
pub mod error;
pub mod model;
pub mod window;

use gpui::{App, WindowOptions};

pub fn run() {
    gpui_platform::application().run(|cx: &mut App| {
        cx.open_window(WindowOptions::default(), |_, cx| {
            cx.new(|cx| window::MainWindow::new(cx))
        })
        .detach_and_log_err(cx);
        cx.activate(true);
    });
}
