class Ninemm < Formula
  desc "Bullet journal on scrap paper, for the terminal"
  homepage "https://bessex.dev/9mm"
  version "0.3.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.3.0/9mm_darwin_arm64.tar.gz"
      sha256 "b6d8ee849c24c18356c08de69a30e1084b201f6af5f8968b49066279827135e6"
    end
    on_intel do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.3.0/9mm_darwin_amd64.tar.gz"
      sha256 "32e88e6d0190d6f087601c94889c73aff15d54cb16492d841653253784f06ad0"
    end
  end
  on_linux do
    on_arm do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.3.0/9mm_linux_arm64.tar.gz"
      sha256 "136cee244f41cff3a7054b5943f0256a529c99b63fe4d76a6981a3f4a7478c42"
    end
    on_intel do
      url "https://github.com/BrandonEssex/9mm_journal/releases/download/v0.3.0/9mm_linux_amd64.tar.gz"
      sha256 "b680de3ab55ba6dcc3ce99ec123537f26003a7a26e04d718fc2d8f9e6671220d"
    end
  end

  def install
    bin.install "9mm"
  end

  test do
    assert_match "fix the tap", shell_output("#{bin}/9mm --dir #{testpath} fix the tap")
  end
end
