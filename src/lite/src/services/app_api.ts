import Taro from '@tarojs/taro'

import { liteAppsUrl } from '../config/api'
import type { LiteApp, LiteAppEntry } from '../models/app'

export async function listLiteApps(): Promise<LiteApp[]> {
  const response = await Taro.request<LiteAppEntry[]>({
    url: liteAppsUrl(),
    method: 'GET',
    header: { Accept: 'application/json' },
    timeout: 10000,
  })
  if (response.statusCode !== 200) {
    throw new Error(`GET /apps?surface=lite 返回 ${response.statusCode}`)
  }
  const data = response.data
  if (!Array.isArray(data)) {
    throw new Error('GET /apps?surface=lite 响应格式不合法')
  }
  return data
    .filter(item => item && typeof item === 'object' && typeof item.id === 'string')
    .map(item => ({
      id: item.id as string,
      name: typeof item.name === 'string' && item.name.trim() ? item.name.trim() : (item.id as string),
      description: typeof item.description === 'string' ? item.description.trim() : '',
      url: typeof item.url === 'string' ? item.url.trim() : '',
      status: item.status === 'live' ? 'live' : 'planned',
    }))
}
