const DEFAULT_API_BASE = 'https://api.quanttide.com/qtcloud'

export function apiBaseUrl(): string {
  const configured = process.env.TARO_APP_API_BASE
  const base = configured && configured.trim() ? configured.trim() : DEFAULT_API_BASE
  return base.replace(/\/+$/, '')
}

export function liteProductsUrl(): string {
  return `${apiBaseUrl()}/products?surface=lite`
}
