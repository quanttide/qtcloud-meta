# 对外展示站 site（meta.cloud.quanttide.com）
#
# 站点 IaC 走工具仓的 static-site 模块：桶 + CDN 域名 + 私有回源（l2_oss_key）
# + SPA 回退改写 + 强制 HTTPS + DNS CNAME，一处参数化。站是主站，域名用裸域
# `<领域>.cloud.quanttide.com`（不带 site 前缀）；`*.cloud.quanttide.com` 泛域名
# 证书直接覆盖，免单签。
#
# 起站与改动都在本地 terraform apply（照 qtcloud-devops 惯例），发版流水线
# deploy-site.yml 只做构建、上传与刷新，不含 terraform——每次发版都跑 apply
# 会撞重复资源或缺 provider。

module "site" {
  source  = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-static-site?ref=aliyun-static-site/v0.3.0"
  name    = "site"
  domain  = "meta.cloud.quanttide.com"
  bucket  = "qtcloud-meta-site"
  project = "qtcloud-meta"
}
