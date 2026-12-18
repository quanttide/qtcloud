import Taro from '@tarojs/taro'

import { apiUrl } from '../config/api'
import type { TenantOption } from '../models/tenant'
import { getAccessToken } from './auth_api'
import { ApiError, request } from './http'

const TENANT_STORAGE_KEY = 'qtcloud-lite-tenant'

function authHeaders(): Record<string, string> {
  const token = getAccessToken()
  if (!token) {
    throw new ApiError('未登录', 401, 'unauthorized')
  }
  return {
    Authorization: `Bearer ${token}`,
  }
}

export function getStoredTenant(): string {
  try {
    const value = Taro.getStorageSync(TENANT_STORAGE_KEY)
    return typeof value === 'string' ? value : ''
  } catch {
    return ''
  }
}

export function storeTenant(tenant: string) {
  try {
    Taro.setStorageSync(TENANT_STORAGE_KEY, tenant)
  } catch {
    // 本地存储不可用时忽略
  }
}

export async function listTenants(): Promise<TenantOption[]> {
  const body = await request<{ tenants?: unknown }>({
    url: apiUrl('/tenants'),
    method: 'GET',
    header: authHeaders(),
  })
  const items = Array.isArray(body.tenants) ? body.tenants : []
  return items
    .filter((item): item is Record<string, any> => Boolean(item) && typeof item === 'object')
    .map(item => ({
      name: typeof item.name === 'string' ? item.name : '',
      title: typeof item.title === 'string' ? item.title : '',
      description: typeof item.description === 'string' ? item.description : '',
      role: typeof item.role === 'string' ? item.role : '',
    }))
    .filter(item => item.name.length > 0)
}
