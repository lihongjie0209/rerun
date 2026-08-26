# rerun

[![Tests](https://github.com/lihongjie0209/rerun/actions/workflows/test.yml/badge.svg)](https://github.com/lihongjie0209/rerun/actions/workflows/test.yml)
[![Release](https://github.com/lihongjie0209/rerun/actions/workflows/release.yml/badge.svg)](https://github.com/lihongjie0209/rerun/actions/workflows/release.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/lihongjie0209/rerun)](https://go.dev/)
[![License](https://img.shields.io/github/license/lihongjie0209/rerun)](./LICENSE)

从已有容器还原完整的 `docker run` 命令。输入可以是：

1. 容器 ID / 名称（内部调用 `docker inspect`）
2. 包含 `docker inspect` 输出的 JSON 文件
3. 标准输入里的 JSON 或容器 ID 列表

行为对齐 [rekcod](https://github.com/nexdrew/rekcod)，并补全了资源限制、健康检查、capabilities、网络、挂载等字段。

## 安装

```bash
go install github.com/lihongjie0209/rerun/cmd/rerun@latest
```

预编译二进制见 [GitHub Releases](https://github.com/lihongjie0209/rerun/releases)。

```bash
make build
```

## 用法

```bash
# 容器 ID / 名称
rerun my-nginx 6653931e39f2

# inspect JSON 文件
docker inspect my-nginx > nginx.json
rerun nginx.json

# 管道 JSON
docker inspect my-nginx | rerun

# 管道容器 ID
docker ps -aq | rerun

# 多行输出
rerun -pretty my-nginx
```

## 标志

| 标志 | 说明 |
| --- | --- |
| `-pretty` | 每个选项一行 |
| `-omit-name` | 不输出 `--name` |
| `-keep-defaults` | 保留镜像自带的 ENV/LABEL/ENTRYPOINT/CMD/USER/WORKDIR/HEALTHCHECK |
| `-version` | 打印版本 |

## 覆盖的 docker run 选项

`--name`、`-d`/`-a`/`-t`/`-i`、`--privileged`、`--runtime`、`--rm`、`--init`、`-v`、`--volumes-from`、`--tmpfs`、`--shm-size`、`-p`、`-P`、`--expose`、`--link`、`--network`、`--ip`、`--ip6`、`--network-alias`、`--mac-address`、`--add-host`、`--dns`、`--dns-search`、`--dns-option`、`--restart`、`--uts`、`--pid`、`--ipc`、`--userns`、`--cgroupns`、`--security-opt`、`--cap-add`、`--cap-drop`、`--device`、`--gpus`、`--group-add`、`--read-only`、`-e`、`-l`、`--annotation`、`-h`、`--domainname`、`-u`、`-w`、`--stop-signal`、`--stop-timeout`、内存/CPU/pids/ulimit/sysctl、`--log-driver`/`--log-opt`、`--health-*`、`--entrypoint`、镜像与命令。

默认值（`bridge` 网络、`runc`、`ipc=private`、64MiB shm、运行时自动分配的 MAC 等）不会写入命令。能 `docker inspect` 到镜像时，会去掉与镜像配置相同的 ENV/LABEL/命令等；多网络会额外输出 `docker network connect`。使用 `-keep-defaults` 可保留镜像默认项。

## 开发

```bash
make test
make test-e2e   # 需要本地 docker 和可用镜像
make build
```

## License

MIT
