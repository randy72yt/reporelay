#!/usr/bin/env sh

set -eu

repo="randy72yt/reporelay"
install_dir="${REPORELAY_INSTALL_DIR:-${HOME}/.local/bin}"
version="${REPORELAY_VERSION:-}"

if [ "${1:-}" = "--uninstall" ]; then
  target="${install_dir}/reporelay"
  if [ -f "${target}" ]; then
    rm "${target}"
    printf 'Removed %s\n' "${target}"
  else
    printf 'RepoRelay is not installed at %s\n' "${target}"
  fi
  exit 0
fi

command -v curl >/dev/null 2>&1 || { printf 'curl is required\n' >&2; exit 1; }

if [ -z "${version}" ]; then
  version="$(curl -fsSL "https://api.github.com/repos/${repo}/releases/latest" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"v\([^"]*\)".*/\1/p' | head -n 1)"
fi
[ -n "${version}" ] || { printf 'Unable to determine the latest RepoRelay version\n' >&2; exit 1; }

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) printf 'Unsupported operating system\n' >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) printf 'Unsupported CPU architecture\n' >&2; exit 1 ;;
esac

asset="reporelay_${version}_${os}_${arch}.tar.gz"
base="https://github.com/${repo}/releases/download/v${version}"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/reporelay.XXXXXX")"
trap 'rm -rf "${tmp}"' EXIT INT TERM

curl -fsSL "${base}/${asset}" -o "${tmp}/${asset}"
curl -fsSL "${base}/checksums.txt" -o "${tmp}/checksums.txt"
expected="$(sed -n "s/[[:space:]]*${asset}$//p" "${tmp}/checksums.txt")"
[ -n "${expected}" ] || { printf 'Checksum not found for %s\n' "${asset}" >&2; exit 1; }
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "${tmp}/${asset}" | awk '{print $1}')"
else
  actual="$(shasum -a 256 "${tmp}/${asset}" | awk '{print $1}')"
fi
[ "${actual}" = "${expected}" ] || { printf 'Checksum verification failed\n' >&2; exit 1; }

tar -xzf "${tmp}/${asset}" -C "${tmp}"
mkdir -p "${install_dir}"
install -m 0755 "${tmp}/reporelay_${version}_${os}_${arch}/reporelay" "${install_dir}/reporelay"
printf 'Installed RepoRelay %s to %s\n' "${version}" "${install_dir}/reporelay"
case ":${PATH}:" in
  *":${install_dir}:"*) ;;
  *) printf 'Add %s to PATH.\n' "${install_dir}" ;;
esac

