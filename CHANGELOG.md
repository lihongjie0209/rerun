# Changelog

## 0.2.2 - 2026-09-02

### Fixed

- `HEALTHCHECK CMD` exec form is quoted once, so values like `it's` round-trip as a single `--health-cmd`.
- Extra `bridge` attachments emit `docker network connect` instead of being dropped.
- `-omit-name` still emits extra `docker network connect` lines, using the container ID.
- Anonymous volumes (64-hex names under `/docker/volumes/`) reconstruct as `-v /dest`, not `-v <hash>:/dest`.
- Only `host.docker.internal` (and related special names) rewrite gateway IPs to `host-gateway`; other extra hosts keep the original IP.
- `--platform` is omitted when it matches the local GOOS/GOARCH and has no variant.
- `--mount type=tmpfs` from `HostConfig.Mounts` is reconstructed as `--tmpfs`, including `size=`.

## 0.2.1 - 2026-08-27

### Fixed

- Calling the reusable CLI entrypoint with an empty argument slice no longer panics.

### Changed

- Image-default detection now inspects each container's immutable image ID instead of querying both the image name and ID.
- Removed a redundant branch from block-device throttle rendering.

## 0.2.0 - 2026-08-26

### Added

- Strip image-default ENV, LABEL, ENTRYPOINT, CMD, USER, WORKDIR, HEALTHCHECK, and EXPOSE when the image can be inspected. Use `-keep-defaults` to keep them.
- Extra user-defined networks emit `docker network connect` (with `--ip` / `--alias`).
- `--platform` from `ImageManifestDescriptor`.
- AppArmor profile, CDI `--device`, Windows `--cpu-count` / `--cpu-percent` / `--io-maxbandwidth` / `--io-maxiops`.
- `--cidfile`, `--detach-keys`, `--console-size` when set.

### Fixed

- Random published ports now use the allocated host port from `NetworkSettings.Ports`.
- Anonymous volumes no longer emit `/var/lib/docker/volumes/...` host paths.
- Bind mount propagation (`shared` / `slave`) is preserved.
- `host.docker.internal` gateway IPs reconstruct as `host-gateway`.
- Skip `--expose` for ports already published with `-p`.
- Skip default `MemorySwap` (2x memory), `PidMode=private`, and `json-file` log driver.
- Windows bind specs like `C:\data:D:\app:ro` parse correctly.
- A non-JSON file in the current directory is not treated as inspect input.
- `Cmd` / `Entrypoint` accept a JSON string or array.

## 0.1.0 - 2026-08-26

### Added

- `rerun` CLI: reconstruct a full `docker run` command from `docker inspect` JSON, a JSON file, or a container id/name.
- GitHub Actions test + GoReleaser release pipeline.
