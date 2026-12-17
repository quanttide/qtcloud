export type ProductStatus = 'live' | 'planned'

export interface LiteProductEntry {
  id?: string
  name?: string
  description?: string
  url?: string
  status?: string
}

export interface LiteProduct {
  id: string
  name: string
  description: string
  url: string
  status: ProductStatus
}

export function statusLabel(status: ProductStatus): string {
  return status === 'live' ? '已上线' : '规划中'
}

export function isLive(product: LiteProduct): boolean {
  return product.status === 'live' && product.url.length > 0
}
