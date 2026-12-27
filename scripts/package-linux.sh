#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
name=stm23-nor-programmer
version=${1:-$(awk -F '"' '/^Version =/{print $2}' FyneApp.toml)}
version=${version#v}
[[ $version =~ ^[0-9]+([.][0-9]+){2}([+-][A-Za-z0-9.+-]+)?$ ]] || exit 2
arch=$(dpkg --print-architecture)
[[ $(go env GOOS) == linux && $(go env GOARCH) == "$arch" ]]
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
root=$work/debian/$name
mkdir -p dist "$root"/{DEBIAN,usr/bin,usr/share/applications,usr/share/pixmaps,usr/share/doc/$name}
CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "$work/$name" .
install -m755 "$work/$name" "$root/usr/bin/"
install -m644 static/icon.png "$root/usr/share/pixmaps/$name.png"
install -m644 LICENSE "$root/usr/share/doc/$name/copyright"
cat > "$root/usr/share/applications/$name.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=STM23 NOR Programmer
Exec=$name
Icon=$name
Terminal=false
Categories=Development;Electronics;
EOF
touch "$work/debian/control"
deps=$(cd "$work" && dpkg-shlibdeps -O -e"debian/$name/usr/bin/$name")
cat > "$root/DEBIAN/control" <<EOF
Package: $name
Version: $version
Architecture: $arch
Section: electronics
Priority: optional
Maintainer: STM23 NOR Programmer contributors <noreply@users.noreply.github.com>
Depends: ${deps#shlibs:Depends=}, libxkbcommon0, libx11-6, libxcursor1, libxi6, libxinerama1, libxrandr2, libxxf86vm1
Description: Desktop interface for the STM32 parallel NOR flash programmer
EOF
dpkg-deb --root-owner-group --build "$root" "dist/${name}_${version}_${arch}.deb"
tar -cJf "dist/$name-$version-linux-$arch.tar.xz" -C "$work" "$name" -C "$PWD" LICENSE
