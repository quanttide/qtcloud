import Taro from '@tarojs/taro'

import { isLive, type LiteProduct } from '../models/product'

export function copyExternalUrl(url: string) {
  if (!url) {
    Taro.showToast({ title: '该功能暂未开放', icon: 'none' })
    return
  }
  Taro.setClipboardData({ data: url })
    .then(() => {
      Taro.showToast({ title: '链接已复制，请在浏览器打开', icon: 'none' })
    })
    .catch(() => {
      Taro.showModal({
        title: '复制失败',
        content: `无法自动复制链接，请重试或手动打开：\n${url}`,
        confirmText: '重试',
        cancelText: '取消',
        success: result => {
          if (result.confirm) {
            copyExternalUrl(url)
          }
        },
      })
    })
}

export function openExternalUrl(url: string) {
  if (!url) {
    Taro.showToast({ title: '该功能暂未开放', icon: 'none' })
    return
  }
  if (process.env.TARO_ENV === 'h5') {
    window.open(url, '_blank')
    return
  }
  // 小程序不能直接跳外部域名：复制链接，提示浏览器打开
  copyExternalUrl(url)
}

export function openFeature(product: LiteProduct) {
  if (!isLive(product)) {
    Taro.showToast({ title: '该功能规划中，暂未开放', icon: 'none' })
    return
  }
  openExternalUrl(product.url)
}
