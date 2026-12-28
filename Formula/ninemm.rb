class Ninemm < Formula
  desc "Bullet journal on scrap paper, for the terminal"
  homepage "https://bessex.dev/9mm"
  version "0.2.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.2.0/9mm_darwin_arm64.tar.gz"
      sha256 "79815af745dfa1982cf7c9a1a56d4e06c8afb7c8f37344cd5f57a8d9322f45b2"
    end
    on_intel do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.2.0/9mm_darwin_amd64.tar.gz"
      sha256 "f2179eb88f4ff8c6fad67a87764917a16919606c8e1086f78981ccb9c0e5f864"
    end
  end
  on_linux do
    on_arm do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.2.0/9mm_linux_arm64.tar.gz"
      sha256 "af2402f4d47a9312edb798efe316b911a41f6f2100438b49be415918cede111a"
    end
    on_intel do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.2.0/9mm_linux_amd64.tar.gz"
      sha256 "d5552f6bb1d58952343f986a8ddc243057410c9bef64a24f72f4d87e9efe064f"
    end
  end

  def install
    bin.install "9mm"
  end

  test do
    assert_match "fix the tap", shell_output("#{bin}/9mm --dir #{testpath} fix the tap")
  end
end
