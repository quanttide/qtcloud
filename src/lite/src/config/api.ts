const DEFAULT_API_BASE = 'https://qtcloud-prod-assxhjdbjh.cn-hangzhou.fcapp.run'
const DEFAULT_AUTH_BASE = 'https://api.quanttide.com/qtcloud-auth'

function trimBase(value: string | undefined, fallback: string): string {
  const configured = value && value.trim() ? value.trim() : fallback
  return configured.replace(/\/+$/, '')
}

export function apiBaseUrl(): string {
  return trimBase(process.env.TARO_APP_API_BASE, DEFAULT_API_BASE)
}

export function authBaseUrl(): string {
  return trimBase(process.env.TARO_APP_AUTH_BASE, DEFAULT_AUTH_BASE)
}

export function apiUrl(path: string): string {
  return `${apiBaseUrl()}${path}`
}

export function authUrl(path: string): string {
  return `${authBaseUrl()}${path}`
}

export function liteProductsUrl(): string {
  return apiUrl('/products?surface=lite')
}
