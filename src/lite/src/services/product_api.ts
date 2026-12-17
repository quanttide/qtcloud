import Taro from '@tarojs/taro'

import { liteProductsUrl } from '../config/api'
import type { LiteProduct, LiteProductEntry } from '../models/product'

export async function listLiteProducts(): Promise<LiteProduct[]> {
  const response = await Taro.request<LiteProductEntry[]>({
    url: liteProductsUrl(),
    method: 'GET',
    header: { Accept: 'application/json' },
    timeout: 10000,
  })
  if (response.statusCode !== 200) {
    throw new Error(`GET /products?surface=lite 返回 ${response.statusCode}`)
  }
  const data = response.data
  if (!Array.isArray(data)) {
    throw new Error('GET /products?surface=lite 响应格式不合法')
  }
  return data
    .filter(item => item && typeof item === 'object' && typeof item.id === 'string')
    .map(item => ({
      id: item.id as string,
      name: item.name?.trim() || (item.id as string),
      description: item.description?.trim() || '',
      url: item.url?.trim() || '',
      status: item.status === 'live' ? 'live' : 'planned',
    }))
}
