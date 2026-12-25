# Copyright 2026 eskrid. Distributed under the terms of the MIT license.
EAPI=8

inherit go-module

DESCRIPTION="Privacy-respecting self-hosted metasearch engine"
HOMEPAGE="https://github.com/eskridd/SearUp"
EGIT_REPO_URI="https://github.com/eskridd/SearUp.git"

LICENSE="MIT"
SLOT="0"
KEYWORDS=""

src_compile() {
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o searup ./cmd/searup || die
}

src_install() {
  dobin searup
  insinto /etc/searup
  doins config/engines.yaml
  newinitd packaging/openrc/searup.initd searup
}