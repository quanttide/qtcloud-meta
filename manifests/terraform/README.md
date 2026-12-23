# manifests/terraform

qtcloud-meta 的云资源清单：provider（FC 3.0 容器 + 数据桶）与 site（静态网站模块）。

## 状态

远程状态在 OSS 桶 `quanttide-terraform-state`，状态键 `qtcloud-meta/terraform.tfstate`。

## 文件

| 文件 | 内容 |
|---|---|
| `main.tf` | 站点：工具仓模块 `quanttide-terraform-toolkit//modules/aliyun-static-site@v0.3.0`，域名 `meta.cloud.quanttide.com`、桶 `qtcloud-meta-site` |
| `fc.tf` | FC 函数 `qtcloud-meta-prod`（custom-container，端口 8080）、HTTP 触发器（`authType=anonymous`）、默认角色 |
| `oss.tf` | provider 数据桶 `qtcloud-meta-provider`（私有） |
| `variables.tf` / `locals.tf` | 变量与 `<app>-<env>` 命名 |
| `outputs.tf` | 函数地址、桶名、CDN 域名与网关接入清单（网关路由不在 state 里，仅留审计记录） |

## 起站顺序（别颠倒）

1. **站点**：本地 `terraform apply -target=module.site` 一次建好桶 / CDN / DNS / 私有回源 / SPA 回退 / https_force；证书复用 `*.cloud.quanttide.com` 泛域名，主站裸域是一层子域，直接覆盖，免单签。
2. **镜像仓先建好**：ACR 仓库 `quanttide/qtcloud-meta-provider`（PUBLIC）须由主账号在控制台创建——流水线只推镜像不建仓。
3. `provider/v*` 标签触发 `deploy-provider.yml`：质量门禁 → 推镜像（tag `<版本>-<短commit>`）→ 只 apply 桶 / 角色 / 函数 / 触发器 → 回读 `/version` 与 `/healthz`。
4. `site/*` 标签触发 `deploy-site.yml`：构建上传并刷新 CDN（不含 terraform）。
5. **网关登记**：`api.quanttide.com/qtcloud-meta/*` 的路由正本在范畴仓 `categories/quanttide-platform/scripts/api-gateway/deploy.sh`，本仓 CI 管不到；漏了就是「部署成功、端点 404」。

## 本地

```bash
cd manifests/terraform
terraform init -input=false \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud-meta/terraform.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform validate
terraform apply -target=module.site
```

`image`、`oss_access_key_id`、`oss_access_key_secret` 三个变量由 CI 注入；本地跑 provider 资源时需 `terraform.tfvars`（照 `terraform.tfvars.example` 填，不入库）。模块从 GitHub 拉取，需要 `git`；本机 provider 插件可从兄弟 app 的 `manifests/terraform/.terraform/providers` 拷来避免重复下载。
