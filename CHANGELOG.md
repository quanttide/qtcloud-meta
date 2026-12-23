# Changelog

> 组件版本记录在各组件 CHANGELOG：`src/site/CHANGELOG.md`、`src/cli/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/studio/CHANGELOG.md`、`src/provider/CHANGELOG.md`。

## [Unreleased]

### Added

- 起对外介绍页 `src/site`（`site/v0.1.0-alpha.1`，域名 `meta.cloud.quanttide.com`）与服务端 `src/provider`（`provider/v0.1.0-alpha.1`，经 `api.quanttide.com/qtcloud-meta` 暴露 `/healthz`、`/version`、`/me`）
- 云资源清单 `manifests/terraform`（FC 函数 `qtcloud-meta-prod`、数据桶 `qtcloud-meta-provider`、站点桶 `qtcloud-meta-site` 与 CDN / DNS）与两条发布流水线 `deploy-site.yml`、`deploy-provider.yml`
