# JSONUI's own tap; not a Homebrew core formula.
class Jsonui < Formula
  desc "Interactive terminal explorer for JSON, JSON Lines and embedded JSON"
  homepage "https://github.com/NumbBoi12/jsonui"
  version "1.2.0"
  license "Apache-2.0"

  on_macos do
    on_intel do
      url "https://github.com/NumbBoi12/jsonui/releases/download/v1.2.0/jsonui-v1.2.0-darwin-amd64.tar.gz"
      sha256 "3c271c6409b2f74a2a84cac7e0af9cedfd82700af1bc73366e33cba2f9484734"
    end
    on_arm do
      url "https://github.com/NumbBoi12/jsonui/releases/download/v1.2.0/jsonui-v1.2.0-darwin-arm64.tar.gz"
      sha256 "c2381c0495849b9c104f1e443815eb8a182bd0ff349f6514e580a3408bbd4939"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/NumbBoi12/jsonui/releases/download/v1.2.0/jsonui-v1.2.0-linux-amd64.tar.gz"
      sha256 "6a83c5b453d2eea03303480b039cd71a391804f5e8098ec1f6e151360cfc252b"
    end
    on_arm do
      url "https://github.com/NumbBoi12/jsonui/releases/download/v1.2.0/jsonui-v1.2.0-linux-arm64.tar.gz"
      sha256 "cc34af35bcd1bbe484a939073aaaed7e723de044c0616795f4f3047d92efa72b"
    end
  end

  def install
    bin.install "jsonui"
    pkgshare.install "LICENSE.txt", "third-party-notices"
  end

  def caveats
    "Version 1.2.0 is currently published upstream as a pre-release."
  end

  test do
    assert_equal "jsonui v#{version}", shell_output("#{bin}/jsonui -version").strip
  end
end
