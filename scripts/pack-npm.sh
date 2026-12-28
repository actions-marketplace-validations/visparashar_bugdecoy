#!/usr/bin/env bash
# Run from the repository root after GoReleaser.
set -euo pipefail
version=${1#v}
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/package"
cp npm/{cli.cjs,package.json} README.md LICENSE "$stage/package/"
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    dir="$stage/package/native/${os/windows/win32}-${arch/amd64/x64}"
    mkdir -p "$dir"
    archive="dist/bugdecoy_${os}_${arch}"
    if [[ $os == windows ]]; then
      unzip -p "$archive.zip" bugdecoy.exe > "$dir/bugdecoy.exe"
    else
      tar -xzf "$archive.tar.gz" -C "$dir" bugdecoy
      chmod 755 "$dir/bugdecoy"
    fi
  done
done
(
  cd "$stage/package"
  npm pkg set version="$version"
  npm pkg delete private
)
export npm_config_offline=true npm_config_ignore_scripts=true
npm pack "$stage/package" --pack-destination dist
npm install --prefix "$stage/test" --no-audit --no-fund "./dist/bugdecoy-$version.tgz"
npm install --global --prefix "$stage/global" --no-audit "./dist/bugdecoy-$version.tgz"
[[ "$("$stage/global/bin/bugdecoy" version)" == "bugdecoy $version" ]]
cd "$stage/test"
[[ "$(npx bugdecoy version)" == "bugdecoy $version" ]]
