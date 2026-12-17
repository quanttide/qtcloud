# 从根资源迁移到 quanttide-terraform-toolkit 的 aliyun-oss-static-site 模块，
# 保持已有 OSS 桶的 state 地址，避免销毁重建。

moved {
  from = alicloud_oss_bucket.site
  to   = module.static_sites["site"].alicloud_oss_bucket.this
}

moved {
  from = alicloud_oss_bucket_public_access_block.site
  to   = module.static_sites["site"].alicloud_oss_bucket_public_access_block.this
}

moved {
  from = alicloud_oss_bucket_acl.site
  to   = module.static_sites["site"].alicloud_oss_bucket_acl.this
}

moved {
  from = alicloud_oss_bucket.studio
  to   = module.static_sites["studio"].alicloud_oss_bucket.this
}

moved {
  from = alicloud_oss_bucket_public_access_block.studio
  to   = module.static_sites["studio"].alicloud_oss_bucket_public_access_block.this
}

moved {
  from = alicloud_oss_bucket_acl.studio
  to   = module.static_sites["studio"].alicloud_oss_bucket_acl.this
}

moved {
  from = alicloud_oss_bucket.lite
  to   = module.static_sites["lite"].alicloud_oss_bucket.this
}

moved {
  from = alicloud_oss_bucket_public_access_block.lite
  to   = module.static_sites["lite"].alicloud_oss_bucket_public_access_block.this
}

moved {
  from = alicloud_oss_bucket_acl.lite
  to   = module.static_sites["lite"].alicloud_oss_bucket_acl.this
}
