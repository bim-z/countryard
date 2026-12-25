class Countryard < Formula
  desc "Flash isohybrid OS images to SD cards and USB flash drives"
  homepage "https://github.com/bim-z/countryard"
  url "https://github.com/bim-z/countryard/archive/refs/tags/v0.1.0.tar.gz"
  # shortcut: replace sha256 with the v0.1.0 release checksum; until then use brew install --HEAD
  sha256 "0000000000000000000000000000000000000000000000000000000000000000"
  head "https://github.com/bim-z/countryard.git", branch: "main"

  depends_on "go" => :build

  def install
    system "go", "build", "-trimpath", "-o", bin/"countryard", "./cmd"
  end

  test do
    assert_match "countryard", shell_output("#{bin}/countryard --help")
  end
end
