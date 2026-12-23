variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtcloud-meta"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

variable "image" {
  description = "FC 容器镜像（ACR 地址）。由 CI 注入，实例地址属敏感信息不写默认值"
  type        = string
}

variable "oss_data_bucket" {
  description = "provider 运行时数据桶（私有；元云的数据面正本，本版尚无对象）"
  type        = string
  default     = "qtcloud-meta-provider"
}

variable "oss_endpoint" {
  description = "provider 运行时 OSS 接入点（FC 环境变量 QTCLOUD_OSS_ENDPOINT）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_access_key_id" {
  description = "provider 访问数据桶的 AccessKey ID（注入 FC 环境变量 QTCLOUD_OSS_ACCESS_KEY_ID；会明文落 tfstate，后续换角色注入）"
  type        = string
  sensitive   = true
}

variable "oss_access_key_secret" {
  description = "provider 访问数据桶的 AccessKey Secret（注入 FC 环境变量 QTCLOUD_OSS_ACCESS_KEY_SECRET；会明文落 tfstate，后续换角色注入）"
  type        = string
  sensitive   = true
}

variable "api_base_url" {
  description = "API 网关基址（FC 环境变量 QTCLOUD_META_API_BASE_URL）；身份云地址由它派生为 <base>/qtcloud-auth"
  type        = string
  default     = "https://api.quanttide.com"
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}
