import Taro from '@tarojs/taro'

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status?: number,
    readonly code?: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

type RequestMethod = 'GET' | 'POST' | 'PUT' | 'DELETE'

interface RequestOptions {
  url: string
  method?: RequestMethod
  data?: string | Record<string, unknown>
  header?: Record<string, string>
  timeout?: number
}

function parsePayload(data: unknown): Record<string, any> | null {
  if (data && typeof data === 'object' && !Array.isArray(data)) {
    return data as Record<string, any>
  }
  if (typeof data === 'string' && data.trim()) {
    try {
      const parsed = JSON.parse(data)
      return parsed && typeof parsed === 'object' ? (parsed as Record<string, any>) : null
    } catch {
      return null
    }
  }
  return null
}

function errorFromResponse(data: unknown, statusCode: number): ApiError {
  const payload = parsePayload(data)
  const providerError = payload && payload.error
  if (providerError && typeof providerError === 'object') {
    const code = typeof providerError.code === 'string' ? providerError.code : undefined
    const message =
      typeof providerError.message === 'string' && providerError.message.trim()
        ? providerError.message.trim()
        : `请求失败（HTTP ${statusCode}）`
    return new ApiError(message, statusCode, code)
  }
  const code = payload && typeof payload.error === 'string' ? payload.error : undefined
  const description =
    payload && typeof payload.error_description === 'string'
      ? payload.error_description.trim()
      : ''
  const message =
    description || (code ? oauthErrorMessage(code) : '') || `请求失败（HTTP ${statusCode}）`
  return new ApiError(message, statusCode, code)
}

function oauthErrorMessage(code: string): string {
  switch (code) {
    case 'invalid_grant':
      return '账号、密码或验证码不正确'
    case 'account_disabled':
      return '账号已停用，请联系管理员'
    case 'invalid_request':
      return '请求参数不合法'
    case 'invalid_token':
      return '登录已过期，请重新登录'
    default:
      return ''
  }
}

export async function request<T>(options: RequestOptions): Promise<T> {
  let response: { statusCode: number; data: unknown }
  try {
    response = await Taro.request({
      url: options.url,
      method: options.method || 'GET',
      data: options.data as any,
      header: {
        Accept: 'application/json',
        ...(options.header || {}),
      },
      timeout: options.timeout || 15000,
    })
  } catch {
    throw new ApiError('网络不可用，请检查网络后重试', 0, 'network_error')
  }
  if (response.statusCode >= 200 && response.statusCode < 300) {
    return response.data as T
  }
  if (response.statusCode === 502 || response.statusCode === 503 || response.statusCode === 504) {
    throw new ApiError('服务正在唤醒（首次访问约 1 分钟），请稍后重试', response.statusCode)
  }
  throw errorFromResponse(response.data, response.statusCode)
}

export function describeError(error: unknown, fallback = '请稍后重试'): string {
  if (error instanceof ApiError) {
    if (error.status === 401) {
      return '登录已过期，请重新登录'
    }
    if (error.status === 403) {
      return '没有访问权限'
    }
    if (error.status === 404) {
      return '内容不存在或已被移除'
    }
    return error.message || fallback
  }
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}
