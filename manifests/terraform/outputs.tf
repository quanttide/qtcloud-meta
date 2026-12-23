output "fc_function_name" {
  description = "函数计算函数名"
  value       = alicloud_fcv3_function.this.function_name
}

output "fc_http_url" {
  description = "FC HTTP 触发器公网地址（系统级 API 网关接入前的直连入口）"
  value       = try(alicloud_fcv3_trigger.http.http_trigger[0].url_internet, "尚未创建")
}

output "data_bucket" {
  description = "provider 运行时数据桶（元云数据面正本所在）"
  value       = alicloud_oss_bucket.data.bucket
}

output "site_bucket" {
  description = "对外展示站 site 站点桶（static-site 模块建）"
  value       = module.site.bucket
}

output "site_cdn_domain" {
  description = "对外展示站 site 的 CDN 加速域名"
  value       = module.site.domain
}

output "site_cdn_cname" {
  description = "对外展示站 site 的 CDN CNAME（DNS 已由模块建 CNAME，出问题时用它核对）"
  value       = module.site.cdn_cname
}

output "lite_bucket" {
  description = "只读展示站 lite 站点桶（static-site 模块建）"
  value       = module.lite.bucket
}

output "lite_cdn_domain" {
  description = "只读展示站 lite 的 CDN 加速域名"
  value       = module.lite.domain
}

output "lite_cdn_cname" {
  description = "只读展示站 lite 的 CDN CNAME"
  value       = module.lite.cdn_cname
}

# API 网关（传统网关组 qtcloud，路由手动配置；此处仅留审计记录）
#
# 网关只认已声明的「方法 + 路径」，路由不在 terraform state 里——改路由走
# `aliyun cloudapi create-api` / `deploy-api`。正本登记表在范畴仓
# categories/quanttide-platform/scripts/api-gateway/deploy.sh。
# 判读用三层 curl：网关头 I404NF = 没建映射；`404 page not found` = 到了服务但路由表里没有；
# 401 且 body 是业务 JSON = 网关放行、卡在身份校验。
output "apigateway_domain" {
  description = "API 网关自定义域名 + 产品路由前缀"
  value       = "https://api.quanttide.com/qtcloud-meta"
}

output "apigateway_apis" {
  description = "已接入网关的 API 清单（API 名 → 请求方法 + 请求路由 → 回源路径）"
  value = [
    "qtcloud-meta-healthz → GET /qtcloud-meta/healthz → /healthz",
    "qtcloud-meta-version → GET /qtcloud-meta/version → /version",
    "qtcloud-meta-me → GET /qtcloud-meta/me → /me",
  ]
}
