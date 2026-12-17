import Taro from '@tarojs/taro'

import { isLive, type LiteProduct } from '../models/product'

export function openFeature(product: LiteProduct) {
  if (!isLive(product)) {
    Taro.showToast({ title: '该功能规划中，暂未开放', icon: 'none' })
    return
  }
  if (process.env.TARO_ENV === 'h5') {
    window.open(product.url, '_blank')
    return
  }
  // 小程序不能直接跳外部域名：复制链接，提示浏览器打开
  Taro.setClipboardData({ data: product.url })
  Taro.showToast({ title: '链接已复制，浏览器打开', icon: 'none' })
}
