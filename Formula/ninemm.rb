class Ninemm < Formula
  desc "Bullet journal on scrap paper, for the terminal"
  homepage "https://bessex.dev/9mm"
  version "0.1.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.1.0/9mm_darwin_arm64.tar.gz"
      sha256 "133e4dbef36ab799294eda44c8762a420f171280ea8c40155912243535639c45"
    end
    on_intel do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.1.0/9mm_darwin_amd64.tar.gz"
      sha256 "e7f6f1754b03bffa7497d0447ba5a6227d6ba1eb604b46f93769d28df77192a5"
    end
  end
  on_linux do
    on_arm do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.1.0/9mm_linux_arm64.tar.gz"
      sha256 "e124e3f064b9f2ee6c10566c4721a89bf72c3de58fdc13626bdae5e1ce1fca14"
    end
    on_intel do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.1.0/9mm_linux_amd64.tar.gz"
      sha256 "bfe56c3457c0e97006d82ce2ecd24e61a0e76ec27e8bc4522a23f3cb8ffbdcce"
    end
  end

  def install
    bin.install "9mm"
  end

  test do
    assert_match "fix the tap", shell_output("#{bin}/9mm --dir #{testpath} fix the tap")
  end
end
