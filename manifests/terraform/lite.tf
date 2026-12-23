# 只读展示站 lite（lite.meta.cloud.quanttide.com）
#
# 同一个 static-site 模块，只差参数：桶 qtcloud-meta-lite、域名 lite.<领域>.cloud。
# lite 是网页版只读展示（Vite + React），数据请求 provider 的
# `https://api.quanttide.com/qtcloud-meta/categories`。
#
# 证书：lite.meta.cloud.quanttide.com 是四层子域，`*.cloud.quanttide.com` 泛域名盖不到，
# 须 acme.sh 单域名签发并绑定；首次部署只建桶 / CDN / DNS，证书就位后再开 https_force。

module "lite" {
  source  = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-static-site?ref=aliyun-static-site/v0.3.0"
  name    = "lite"
  domain  = "lite.meta.cloud.quanttide.com"
  bucket  = "qtcloud-meta-lite"
  project = "qtcloud-meta"

  # 证书：*.meta.cloud.quanttide.com 泛域名（四层子域盖不到 *.cloud，单独签发），
  # 已绑定到本 CDN 域名，故此处打开强制 HTTPS
  enable_https = true
}
