class CountryardGui < Formula
  desc "Desktop GUI for flashing isohybrid OS images"
  homepage "https://github.com/bim-z/countryard"
  url "https://github.com/bim-z/countryard/archive/refs/tags/v0.1.0.tar.gz"
  # shortcut: replace sha256 with the v0.1.0 release checksum; until then use brew install --HEAD
  sha256 "0000000000000000000000000000000000000000000000000000000000000000"
  head "https://github.com/bim-z/countryard.git", branch: "main"

  depends_on "rust" => :build

  def install
    system "cargo", "install", "--root", prefix, "--path", "."
  end

  test do
    assert_path_exists bin/"countryard-gui"
  end
end
