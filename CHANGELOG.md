# Changelog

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
