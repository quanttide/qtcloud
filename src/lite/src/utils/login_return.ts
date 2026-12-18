import Taro from '@tarojs/taro'

const RETURN_KEY = 'qtcloud-lite-return'

export interface LoginReturnTarget {
  returnToOffice?: boolean
  tenant?: string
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
    if (!parsed || parsed.returnToOffice !== true) {
      return null
    }
    return {
      returnToOffice: true,
      tenant: typeof parsed.tenant === 'string' ? parsed.tenant : undefined,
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
