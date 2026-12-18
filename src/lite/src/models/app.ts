export type AppStatus = 'live' | 'planned'

export interface LiteAppEntry {
  id?: string
  name?: string
  description?: string
  url?: string
  status?: string
}

export interface LiteApp {
  id: string
  name: string
  description: string
  url: string
  status: AppStatus
}

export function statusLabel(status: AppStatus): string {
  return status === 'live' ? '已上线' : '规划中'
}

export function isLive(app: LiteApp): boolean {
  return app.status === 'live' && app.url.length > 0
}
