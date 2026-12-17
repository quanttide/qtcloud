import Taro from '@tarojs/taro'

import { authUrl } from '../config/api'
import type { AccountUser } from '../models/account'
import { ApiError, request } from './http'

const TOKEN_KEY = 'quanttide-auth-jwt'

const SMS_ERROR_HINTS: Record<string, string> = {
  invalid_grant: '验证码无效或已过期',
  account_disabled: '账号已停用，请联系管理员',
  invalid_request: '手机号格式无效',
}

export function getAccessToken(): string {
  try {
    const token = Taro.getStorageSync(TOKEN_KEY)
    return typeof token === 'string' ? token : ''
  } catch {
    return ''
  }
}

export function setAccessToken(token: string) {
  Taro.setStorageSync(TOKEN_KEY, token)
}

export function clearAccessToken() {
  try {
    Taro.removeStorageSync(TOKEN_KEY)
  } catch {
    // 本地存储不可用时忽略
  }
}

function formBody(values: Record<string, string>): string {
  return Object.entries(values)
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(value)}`)
    .join('&')
}

async function tokenRequest(values: Record<string, string>): Promise<string> {
  try {
    const response = await request<{ access_token?: string }>({
      url: authUrl('/oauth/token'),
      method: 'POST',
      data: formBody(values),
      header: { 'Content-Type': 'application/x-www-form-urlencoded' },
    })
    if (!response.access_token) {
      throw new ApiError('登录响应缺少 access_token')
    }
    return response.access_token
  } catch (error) {
    if (error instanceof ApiError && error.code === 'invalid_grant') {
      throw new ApiError('账号、密码或验证码不正确', error.status, error.code)
    }
    throw error
  }
}

export async function loginWithPassword(username: string, password: string): Promise<string> {
  return tokenRequest({
    grant_type: 'password',
    username: username.trim(),
    password,
  })
}

export async function loginWithSms(phone: string, code: string): Promise<string> {
  try {
    return await tokenRequest({
      grant_type: 'sms_code',
      phone: phone.trim(),
      code: code.trim(),
    })
  } catch (error) {
    if (error instanceof ApiError && error.code) {
      const hint = SMS_ERROR_HINTS[error.code]
      if (hint) {
        throw new ApiError(hint, error.status, error.code)
      }
    }
    throw error
  }
}

export async function sendSmsCode(phone: string): Promise<void> {
  try {
    await request<{ message?: string }>({
      url: authUrl('/oauth/sms/send'),
      method: 'POST',
      data: { phone: phone.trim() },
      header: { 'Content-Type': 'application/json' },
    })
  } catch (error) {
    if (error instanceof ApiError && error.status === 429) {
      throw new ApiError('验证码发送太频繁或已达今日上限，请稍后再试', 429)
    }
    if (error instanceof ApiError && error.code === 'invalid_request') {
      throw new ApiError('手机号格式无效', error.status, error.code)
    }
    throw error
  }
}

export async function fetchUserInfo(): Promise<AccountUser> {
  const token = getAccessToken()
  if (!token) {
    throw new ApiError('未登录', 401, 'unauthorized')
  }
  const body = await request<Record<string, any>>({
    url: authUrl('/userinfo'),
    method: 'GET',
    header: { Authorization: `Bearer ${token}` },
  })
  return {
    sub: typeof body.sub === 'string' ? body.sub : '',
    username: typeof body.username === 'string' ? body.username : '',
    email: typeof body.email === 'string' ? body.email : '',
    emailVerified: body.email_verified === true,
    phone: typeof body.phone === 'string' ? body.phone : '',
    phoneVerified: body.phone_verified === true,
    nickname: typeof body.nickname === 'string' ? body.nickname : '',
    isActive: body.is_active !== false,
    updatedAt: typeof body.updated_at === 'string' ? body.updated_at : '',
  }
}
