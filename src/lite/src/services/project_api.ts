import Taro from '@tarojs/taro'

import { apiUrl } from '../config/api'
import type {
  ProjectCategory,
  ProjectResource,
  ProjectResourceDetail,
  ProjectResourcePage,
  ProjectSummary,
  TenantOption,
} from '../models/project'
import { getAccessToken } from './auth_api'
import { ApiError, request } from './http'

const TENANT_STORAGE_KEY = 'qtcloud-lite-tenant'
const OFFICE_PROJECT_STORAGE_PREFIX = 'qtcloud-lite-office-project:'

function authHeaders(tenant?: string): Record<string, string> {
  const token = getAccessToken()
  if (!token) {
    throw new ApiError('未登录', 401, 'unauthorized')
  }
  return {
    Authorization: `Bearer ${token}`,
    ...(tenant ? { 'X-Qtcloud-Tenant': tenant } : {}),
  }
}

function encode(value: string): string {
  return encodeURIComponent(value)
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

export function getStoredOfficeProject(tenant: string): string {
  try {
    const value = Taro.getStorageSync(`${OFFICE_PROJECT_STORAGE_PREFIX}${tenant}`)
    return typeof value === 'string' ? value : ''
  } catch {
    return ''
  }
}

export function storeOfficeProject(tenant: string, project: string) {
  try {
    const key = `${OFFICE_PROJECT_STORAGE_PREFIX}${tenant}`
    if (project) {
      Taro.setStorageSync(key, project)
    } else {
      Taro.removeStorageSync(key)
    }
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

export async function listProjects(tenant: string): Promise<ProjectSummary[]> {
  const body = await request<{ projects?: unknown }>({
    url: apiUrl('/projects?withCounts=1'),
    method: 'GET',
    header: authHeaders(tenant),
  })
  const items = Array.isArray(body.projects) ? body.projects : []
  return items
    .filter((item): item is Record<string, any> => Boolean(item) && typeof item === 'object')
    .map(item => ({
      name: typeof item.name === 'string' ? item.name : '',
      title: typeof item.title === 'string' && item.title ? item.title : String(typeof item.name === 'string' ? item.name : ''),
      description: typeof item.description === 'string' ? item.description : '',
      categories: Array.isArray(item.categories)
        ? item.categories.filter((c: unknown): c is string => typeof c === 'string')
        : [],
      resources: typeof item.resources === 'number' ? item.resources : 0,
      updatedAt: typeof item.updatedAt === 'string' ? item.updatedAt : undefined,
    }))
    .filter(item => item.name.length > 0)
}

export async function getProject(tenant: string, project: string): Promise<ProjectSummary | null> {
  try {
    const item = await request<Record<string, any>>({
      url: apiUrl(`/projects/${encode(project)}?withCounts=1`),
      method: 'GET',
      header: authHeaders(tenant),
    })
    if (!item || typeof item !== 'object') {
      return null
    }
    return {
      name: typeof item.name === 'string' ? item.name : project,
      title: typeof item.title === 'string' && item.title ? item.title : project,
      description: typeof item.description === 'string' ? item.description : '',
      categories: Array.isArray(item.categories)
        ? item.categories.filter((c: unknown): c is string => typeof c === 'string')
        : [],
      resources: typeof item.resources === 'number' ? item.resources : 0,
      updatedAt: typeof item.updatedAt === 'string' ? item.updatedAt : undefined,
    }
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      return null
    }
    throw error
  }
}

export async function listCategories(
  tenant: string,
  project: string,
): Promise<ProjectCategory[]> {
  const body = await request<{ categories?: unknown }>({
    url: apiUrl(`/projects/${encode(project)}/categories?withCounts=1`),
    method: 'GET',
    header: authHeaders(tenant),
  })
  const items = Array.isArray(body.categories) ? body.categories : []
  return items
    .filter((item): item is Record<string, any> => Boolean(item) && typeof item === 'object')
    .map(item => ({
      name: typeof item.name === 'string' ? item.name : '',
      title: typeof item.title === 'string' && item.title ? item.title : String(typeof item.name === 'string' ? item.name : ''),
      resources: typeof item.resources === 'number' ? item.resources : 0,
      updatedAt: typeof item.updatedAt === 'string' ? item.updatedAt : undefined,
    }))
    .filter(item => item.name.length > 0)
}

export async function listResources(
  tenant: string,
  project: string,
  category: string,
  cursor?: string,
): Promise<ProjectResourcePage> {
  const params = ['limit=20']
  if (cursor) {
    params.push(`cursor=${encodeURIComponent(cursor)}`)
  }
  const body = await request<Record<string, any>>({
    url: apiUrl(
      `/projects/${encode(project)}/categories/${encode(category)}/resources?${params.join('&')}`,
    ),
    method: 'GET',
    header: authHeaders(tenant),
  })
  const items = Array.isArray(body.resources) ? body.resources : []
  const resources: ProjectResource[] = items
    .filter((item: unknown): item is Record<string, any> => Boolean(item) && typeof item === 'object')
    .map((item: Record<string, any>) => ({
      name: typeof item.name === 'string' ? item.name : '',
      size: typeof item.size === 'number' ? item.size : 0,
      etag: typeof item.etag === 'string' ? item.etag : undefined,
      updatedAt: typeof item.updatedAt === 'string' ? item.updatedAt : undefined,
    }))
    .filter((item: ProjectResource) => item.name.length > 0)
  const nextCursor = typeof body.nextCursor === 'string' && body.nextCursor ? body.nextCursor : undefined
  return { resources, nextCursor }
}

export async function getResource(
  tenant: string,
  project: string,
  category: string,
  resource: string,
): Promise<ProjectResourceDetail> {
  const body = await request<Record<string, any>>({
    url: apiUrl(
      `/projects/${encode(project)}/categories/${encode(category)}/resources/${encode(resource)}`,
    ),
    method: 'GET',
    header: authHeaders(tenant),
  })
  return {
    name: typeof body.name === 'string' ? body.name : resource,
    size: typeof body.size === 'number' ? body.size : 0,
    etag: typeof body.etag === 'string' ? body.etag : undefined,
    updatedAt: typeof body.updatedAt === 'string' ? body.updatedAt : undefined,
    contentType: typeof body.contentType === 'string' ? body.contentType : undefined,
    content: typeof body.content === 'string' ? body.content : '',
  }
}
