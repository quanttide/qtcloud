import Taro from '@tarojs/taro'

const RETURN_KEY = 'qtcloud-lite-return'

export interface LoginReturnTarget {
  returnToProjects?: boolean
  returnToOffice?: boolean
  view?: 'project' | 'resource'
  tenant?: string
  project?: string
  category?: string
  resource?: string
}

export function setLoginReturn(target: LoginReturnTarget) {
  try {
    Taro.setStorageSync(RETURN_KEY, JSON.stringify(target))
  } catch {
    // 本地存储不可用时忽略
  }
}

export function getLoginReturn(): LoginReturnTarget | null {
  try {
    const raw = Taro.getStorageSync(RETURN_KEY)
    if (typeof raw !== 'string' || !raw) {
      return null
    }
    const parsed = JSON.parse(raw) as Partial<LoginReturnTarget>
    if (!parsed || (parsed.returnToProjects !== true && parsed.returnToOffice !== true)) {
      return null
    }
    return {
      returnToProjects: parsed.returnToProjects === true,
      returnToOffice: parsed.returnToOffice === true,
      view: parsed.view === 'resource' ? 'resource' : parsed.view === 'project' ? 'project' : undefined,
      tenant: typeof parsed.tenant === 'string' ? parsed.tenant : undefined,
      project: typeof parsed.project === 'string' ? parsed.project : undefined,
      category: typeof parsed.category === 'string' ? parsed.category : undefined,
      resource: typeof parsed.resource === 'string' ? parsed.resource : undefined,
    }
  } catch {
    return null
  }
}

export function clearLoginReturn() {
  try {
    Taro.removeStorageSync(RETURN_KEY)
  } catch {
    // 本地存储不可用时忽略
  }
}
