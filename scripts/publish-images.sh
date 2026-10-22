#!/usr/bin/env bash
set -Eeuo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/publish-images.sh [DOCKERHUB_USERNAME] [PLATFORM] [--no-push]

Builds and pushes changed images:
  DOCKERHUB_USERNAME/shivraje-api:API_VERSION
  DOCKERHUB_USERNAME/shivraje-admin-web:FRONTEND_VERSION
and updates each changed image's :latest tag.

API_VERSION is read from services/api/VERSION.
FRONTEND_VERSION is read from apps/admin-web/VERSION.
DOCKERHUB_USERNAME defaults to laxmanpawar.
PLATFORM defaults to linux/amd64.

Use --no-push to build changed images locally without pushing them.
Authenticate first with: docker login -u DOCKERHUB_USERNAME
EOF
}

fail() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

dockerhub_user="laxmanpawar"
platform="linux/amd64"
no_push=false
positionals=()

for arg in "$@"; do
  case "$arg" in
    --no-push)
      no_push=true
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --*)
      fail "unknown option '$arg'"
      ;;
    *)
      positionals+=("$arg")
      ;;
  esac
done

[[ ${#positionals[@]} -le 2 ]] || {
  usage
  exit 2
}
[[ ${#positionals[@]} -lt 1 ]] || dockerhub_user="${positionals[0]}"
[[ ${#positionals[@]} -lt 2 ]] || platform="${positionals[1]}"

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
api_version_file="$root/services/api/VERSION"
frontend_version_file="$root/apps/admin-web/VERSION"
state_file="$root/.image-publish-state"

[[ "$dockerhub_user" =~ ^[a-z0-9]+([._-][a-z0-9]+)*$ ]] ||
  fail "Docker Hub username must use lowercase letters, numbers, dots, underscores, or hyphens."
[[ "$platform" =~ ^linux/(amd64|arm64|arm/v[0-9]+)$ ]] ||
  fail "unsupported platform '$platform'; expected linux/amd64, linux/arm64, or linux/arm/v7."
command -v docker >/dev/null 2>&1 || fail "Docker CLI is not installed or is not on PATH."
docker buildx version >/dev/null 2>&1 || fail "Docker Buildx is required."

[[ -f "$api_version_file" ]] || fail "API version file not found: $api_version_file"
[[ -f "$frontend_version_file" ]] || fail "frontend version file not found: $frontend_version_file"

api_version="$(tr -d '[:space:]' < "$api_version_file")"
frontend_version="$(tr -d '[:space:]' < "$frontend_version_file")"
[[ "$api_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] ||
  fail "$api_version_file must contain a semantic version such as 1.2.3."
[[ "$frontend_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] ||
  fail "$frontend_version_file must contain a semantic version such as 1.2.3."

cd "$root"
declare -A state=()
if [[ -f "$state_file" ]]; then
  while IFS='=' read -r key value; do
    [[ -n "$key" ]] && state["$key"]="$value"
  done < "$state_file"
fi

source_fingerprint() {
  local source_dir="$1"
  local dockerfile="$2"
  {
    sha256sum .dockerignore "$dockerfile"
    find "$source_dir" \
      -type d \( -name node_modules -o -name dist -o -name build -o -name .dart_tool \) -prune -o \
      -type f ! -name '.env' ! -name '.env.*' -print0 |
      sort -z |
      xargs -0 sha256sum
  } | sha256sum | awk '{print $1}'
}

save_state() {
  local temp_file="${state_file}.tmp"
  : > "$temp_file"
  for key in \
    api_built_hash api_built_version api_built_platform api_built_repo \
    api_pushed_hash api_pushed_version api_pushed_platform api_pushed_repo \
    frontend_built_hash frontend_built_version frontend_built_platform frontend_built_repo \
    frontend_pushed_hash frontend_pushed_version frontend_pushed_platform frontend_pushed_repo; do
    printf '%s=%s\n' "$key" "${state[$key]:-}" >> "$temp_file"
  done
  mv "$temp_file" "$state_file"
}

process_image() {
  local name="$1"
  local repo="$2"
  local version="$3"
  local fingerprint="$4"
  local dockerfile="$5"
  local old_built_hash="${state[${name}_built_hash]:-}"
  local old_built_version="${state[${name}_built_version]:-}"
  local old_built_platform="${state[${name}_built_platform]:-}"
  local old_built_repo="${state[${name}_built_repo]:-}"
  local old_pushed_hash="${state[${name}_pushed_hash]:-}"
  local old_pushed_version="${state[${name}_pushed_version]:-}"
  local old_pushed_platform="${state[${name}_pushed_platform]:-}"
  local old_pushed_repo="${state[${name}_pushed_repo]:-}"
  local local_image_ready=false

  if [[ "$old_pushed_hash" == "$fingerprint" &&
        "$old_pushed_version" == "$version" &&
        "$old_pushed_platform" == "$platform" &&
        "$old_pushed_repo" == "$repo" ]]; then
    printf '%s unchanged (%s); skipping build and push.\n' "$name" "$version"
    return
  fi

  if [[ "$old_built_hash" == "$fingerprint" &&
        "$old_built_version" == "$version" &&
        "$old_built_platform" == "$platform" &&
        "$old_built_repo" == "$repo" ]] &&
      docker image inspect "$repo:$version" >/dev/null 2>&1 &&
      docker image inspect "$repo:latest" >/dev/null 2>&1; then
    local_image_ready=true
  fi

  if [[ "$local_image_ready" == true ]]; then
    printf '%s source unchanged; reusing local image %s:%s.\n' "$name" "$repo" "$version"
    if [[ "$no_push" == true ]]; then
      printf '  --no-push set; nothing to push for %s.\n' "$name"
      return
    fi
    docker push "$repo:$version"
    docker push "$repo:latest"
  else
    printf '%s changed or has no matching local image; building %s:%s.\n' "$name" "$repo" "$version"
    if [[ "$no_push" == true ]]; then
      docker buildx build \
        --platform "$platform" \
        --pull \
        --load \
        --file "$dockerfile" \
        --tag "$repo:$version" \
        --tag "$repo:latest" \
        .
    else
      docker buildx build \
        --platform "$platform" \
        --pull \
        --push \
        --file "$dockerfile" \
        --tag "$repo:$version" \
        --tag "$repo:latest" \
        .
    fi
  fi

  state["${name}_built_hash"]="$fingerprint"
  state["${name}_built_version"]="$version"
  state["${name}_built_platform"]="$platform"
  state["${name}_built_repo"]="$repo"
  if [[ "$no_push" == false ]]; then
    state["${name}_pushed_hash"]="$fingerprint"
    state["${name}_pushed_version"]="$version"
    state["${name}_pushed_platform"]="$platform"
    state["${name}_pushed_repo"]="$repo"
  fi
  save_state
}

api_fingerprint="$(source_fingerprint services/api services/api/Dockerfile)"
frontend_fingerprint="$(source_fingerprint apps/admin-web apps/admin-web/Dockerfile)"

printf 'Docker Hub account: %s\nPlatform: %s\n' "$dockerhub_user" "$platform"
[[ "$no_push" == true ]] && printf 'Mode: build only (--no-push)\n'

process_image api "$dockerhub_user/shivraje-api" "$api_version" \
  "$api_fingerprint" services/api/Dockerfile
process_image frontend "$dockerhub_user/shivraje-admin-web" "$frontend_version" \
  "$frontend_fingerprint" apps/admin-web/Dockerfile
