#!/usr/bin/env bash
set -euo pipefail
bundle_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
if [[ "${EUID}" -ne 0 ]]; then
    echo 'Please run with sudo bash install.sh / Bitte mit sudo bash install.sh starten.' >&2
    exit 1
fi
if [[ "${1:-}" == '--install-docker' ]]; then
    shift
    # Optional bootstrap, based on Docker's official Ubuntu repository instructions:
    # https://docs.docker.com/engine/install/ubuntu/#install-using-the-apt-repository
    . /etc/os-release
    if [[ "${ID}" != ubuntu || ! "${VERSION_ID}" =~ ^(22\.04|24\.04)$ ]]; then
        echo 'Automatic Docker setup supports Ubuntu 22.04/24.04. Install Docker and Compose manually on other Linux distributions.' >&2
        exit 1
    fi
    if ! command -v docker >/dev/null; then
        for conflicting_package in docker.io docker-compose docker-compose-v2 containerd runc; do
            if dpkg-query -W -f='${Status}' "${conflicting_package}" 2>/dev/null | grep -q 'ok installed'; then
                echo "Existing package ${conflicting_package}: resolve Docker package conflicts first. No packages were removed." >&2
                exit 1
            fi
        done
        apt-get update
        apt-get install -y ca-certificates curl python3
        install -m 0755 -d /etc/apt/keyrings
        curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
        chmod a+r /etc/apt/keyrings/docker.asc
        if [[ -e /etc/apt/sources.list.d/docker.sources || -e /etc/apt/sources.list.d/docker.list ]]; then
            echo 'Existing Docker repository configuration found; install Docker using that repository first.' >&2
            exit 1
        fi
        cat > /etc/apt/sources.list.d/docker.sources <<EOF
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: ${UBUNTU_CODENAME:-$VERSION_CODENAME}
Components: stable
Architectures: $(dpkg --print-architecture)
Signed-By: /etc/apt/keyrings/docker.asc
EOF
        apt-get update
        apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
        systemctl enable --now docker
    fi
fi
if ! command -v python3 >/dev/null; then
    echo 'Python 3 is required / Python 3 wird benötigt: sudo apt-get install python3' >&2
    exit 1
fi
if [[ $# -eq 0 ]]; then set -- install; fi
exec python3 "${bundle_dir}/deploy/install.py" "$@"
