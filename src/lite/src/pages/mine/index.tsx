import { useCallback, useEffect, useRef, useState } from 'react'
import Taro, { useDidShow } from '@tarojs/taro'
import { View, Text, Button, Input } from '@tarojs/components'

import { AUTH_LITE_URL } from '../../config/links'
import type { AccountUser } from '../../models/account'
import {
  clearAccessToken,
  fetchUserInfo,
  getAccessToken,
  loginWithPassword,
  loginWithSms,
  sendSmsCode,
  setAccessToken,
} from '../../services/auth_api'
import { ApiError, describeError } from '../../services/http'
import { initials, maskPhone } from '../../utils/format'
import { clearLoginReturn, getLoginReturn } from '../../utils/login_return'
import { openExternalUrl } from '../../utils/open_feature'
import './index.scss'

type Status = 'loading' | 'guest' | 'error' | 'ready'
type AuthTab = 'login' | 'register'
type LoginMethod = 'password' | 'sms'

export default function MinePage() {
  const [status, setStatus] = useState<Status>('loading')
  const [user, setUser] = useState<AccountUser | null>(null)
  const [error, setError] = useState('')

  const [authTab, setAuthTab] = useState<AuthTab>('login')
  const [loginMethod, setLoginMethod] = useState<LoginMethod>('password')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [phone, setPhone] = useState('')
  const [smsCode, setSmsCode] = useState('')
  const [countdown, setCountdown] = useState(0)
  const [sendingSms, setSendingSms] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [notice, setNotice] = useState('')
  const [noticeError, setNoticeError] = useState(false)
  const statusRef = useRef(status)
  statusRef.current = status
  const showHandlerRef = useRef<() => void>(() => {})

  const loadAccount = useCallback(async (silent = false) => {
    if (!getAccessToken()) {
      setUser(null)
      setStatus('guest')
      return
    }
    if (!silent) {
      setStatus('loading')
    }
    setError('')
    try {
      const info = await fetchUserInfo()
      setUser(info)
      setStatus('ready')
    } catch (err) {
      if (err instanceof ApiError && (err.status === 401 || err.status === 404)) {
        clearAccessToken()
        setUser(null)
        setStatus('guest')
        return
      }
      if (silent) {
        return
      }
      setError(describeError(err, '加载账号信息失败'))
      setStatus('error')
    }
  }, [])

  showHandlerRef.current = () => {
    void loadAccount(statusRef.current === 'ready')
  }

  useDidShow(() => {
    showHandlerRef.current()
  })

  useEffect(() => {
    if (countdown <= 0) {
      return
    }
    const timer = setTimeout(() => setCountdown(value => value - 1), 1000)
    return () => clearTimeout(timer)
  }, [countdown])

  const showNotice = (message: string, isError = true) => {
    setNotice(message)
    setNoticeError(isError)
  }

  const resetNotice = () => {
    setNotice('')
    setNoticeError(false)
  }

  const switchAuthTab = (next: AuthTab) => {
    setAuthTab(next)
    resetNotice()
  }

  const switchLoginMethod = (next: LoginMethod) => {
    setLoginMethod(next)
    resetNotice()
  }

  const requestSmsCode = async () => {
    if (sendingSms || countdown > 0) {
      return
    }
    const target = phone.trim()
    if (!target) {
      showNotice('请输入手机号')
      return
    }
    setSendingSms(true)
    resetNotice()
    try {
      await sendSmsCode(target)
      setCountdown(60)
      showNotice('验证码已发送，请查收短信', false)
    } catch (err) {
      showNotice(describeError(err, '验证码发送失败'))
    } finally {
      setSendingSms(false)
    }
  }

  const finishLogin = async (token: string, message?: string) => {
    setAccessToken(token)
    setPassword('')
    setShowPassword(false)
    setSmsCode('')
    resetNotice()
    await loadAccount()
    if (message) {
      Taro.showToast({ title: message, icon: 'success' })
    }
    const target = getLoginReturn()
    if (target) {
      void Taro.switchTab({
        url: target.returnToOffice ? '/pages/office/index' : '/pages/projects/index',
      })
    }
  }

  const submit = async () => {
    if (submitting) {
      return
    }
    resetNotice()
    if (authTab === 'login' && loginMethod === 'password') {
      if (!username.trim() || !password) {
        showNotice('请输入账号和密码')
        return
      }
      setSubmitting(true)
      try {
        const token = await loginWithPassword(username, password)
        await finishLogin(token)
      } catch (err) {
        showNotice(describeError(err, '登录失败，请检查网络'))
      } finally {
        setSubmitting(false)
      }
      return
    }
    if (!phone.trim() || !smsCode.trim()) {
      showNotice('请输入手机号和验证码')
      return
    }
    setSubmitting(true)
    try {
      const isRegister = authTab === 'register'
      const token = await loginWithSms(phone, smsCode)
      await finishLogin(token, isRegister ? '注册成功' : undefined)
    } catch (err) {
      showNotice(describeError(err, '登录失败，请检查网络'))
    } finally {
      setSubmitting(false)
    }
  }

  const logout = () => {
    void Taro.showModal({
      title: '退出登录',
      content: '退出后需要重新登录才能查看项目。',
      confirmText: '退出',
      confirmColor: '#fa5151',
      success: result => {
        if (!result.confirm) {
          return
        }
        clearAccessToken()
        clearLoginReturn()
        setUser(null)
        setStatus('guest')
        setNotice('')
        setNoticeError(false)
      },
    })
  }

  const renderGuest = () => (
    <>
      <View className='qt-card brandCard'>
        <View className='brandAvatar'>
          <Text className='brandAvatarText'>量</Text>
        </View>
        <Text className='brandTitle'>量潮账号</Text>
        <Text className='brandDesc'>登录后管理个人资料、密码与访问令牌。</Text>
      </View>

      <View className='qt-card'>
        <View className='authTabs'>
          <View
            className={authTab === 'login' ? 'authTab authTabActive' : 'authTab'}
            onClick={() => switchAuthTab('login')}
          >
            <Text className='authTabText'>登录</Text>
          </View>
          <View
            className={authTab === 'register' ? 'authTab authTabActive' : 'authTab'}
            onClick={() => switchAuthTab('register')}
          >
            <Text className='authTabText'>注册</Text>
          </View>
        </View>

        {authTab === 'login' ? (
          <>
            <View className='methodRow'>
              <Text
                className={
                  loginMethod === 'password' ? 'methodItem methodItemActive' : 'methodItem'
                }
                onClick={() => switchLoginMethod('password')}
              >
                密码登录
              </Text>
              <Text
                className={loginMethod === 'sms' ? 'methodItem methodItemActive' : 'methodItem'}
                onClick={() => switchLoginMethod('sms')}
              >
                验证码登录
              </Text>
            </View>

            {loginMethod === 'password' ? (
              <>
                <Text className='fieldLabel'>账号</Text>
                <Input
                  className='fieldInput'
                  placeholder='手机号 / 邮箱 / 用户名'
                  value={username}
                  onInput={event => setUsername(event.detail.value)}
                />
                <Text className='fieldLabel'>密码</Text>
                <View className='passwordRow'>
                  <Input
                    className='fieldInput passwordInput'
                    password={!showPassword}
                    placeholder='请输入密码'
                    value={password}
                    onInput={event => setPassword(event.detail.value)}
                  />
                  <Text
                    className='passwordToggle'
                    onClick={() => setShowPassword(value => !value)}
                  >
                    {showPassword ? '隐藏' : '显示'}
                  </Text>
                </View>
              </>
            ) : (
              <>
                <Text className='fieldLabel'>手机号</Text>
                <Input
                  className='fieldInput'
                  type='number'
                  maxlength={11}
                  placeholder='请输入手机号'
                  value={phone}
                  onInput={event => setPhone(event.detail.value)}
                />
                <Text className='fieldLabel'>验证码</Text>
                <View className='codeRow'>
                  <Input
                    className='fieldInput codeInput'
                    type='number'
                    maxlength={6}
                    confirmType='done'
                    placeholder='6 位验证码'
                    value={smsCode}
                    onInput={event => setSmsCode(event.detail.value)}
                  />
                  <Button
                    className='codeButton'
                    disabled={sendingSms || countdown > 0}
                    onClick={() => { void requestSmsCode() }}
                  >
                    {countdown > 0 ? `${countdown}s 后重发` : sendingSms ? '发送中…' : '发送验证码'}
                  </Button>
                </View>
              </>
            )}
          </>
        ) : (
          <>
            <Text className='authHint'>未注册的手机号验证后自动创建账号，验证通过即登录。</Text>
            <Text className='fieldLabel'>手机号</Text>
            <Input
              className='fieldInput'
              type='number'
              maxlength={11}
              placeholder='请输入手机号'
              value={phone}
              onInput={event => setPhone(event.detail.value)}
            />
            <Text className='fieldLabel'>验证码</Text>
            <View className='codeRow'>
              <Input
                className='fieldInput codeInput'
                type='number'
                maxlength={6}
                confirmType='done'
                placeholder='6 位验证码'
                value={smsCode}
                onInput={event => setSmsCode(event.detail.value)}
              />
              <Button
                className='codeButton'
                disabled={sendingSms || countdown > 0}
                onClick={() => { void requestSmsCode() }}
              >
                {countdown > 0 ? `${countdown}s 后重发` : sendingSms ? '发送中…' : '发送验证码'}
              </Button>
            </View>
          </>
        )}

        {notice ? (
          <Text className={noticeError ? 'noticeText noticeError' : 'noticeText noticeSuccess'}>
            {notice}
          </Text>
        ) : null}

        <Button
          className='qt-primary-button submitButton'
          disabled={submitting}
          onClick={() => { void submit() }}
        >
          {submitting
            ? '提交中…'
            : authTab === 'register'
              ? '注册并登录'
              : loginMethod === 'password'
                ? '登录'
                : '登录'}
        </Button>
      </View>
    </>
  )

  const renderReady = (account: AccountUser) => {
    const displayName = account.nickname || account.username || '量潮用户'
    return (
      <>
        <View className='qt-card profileCard'>
          <View className='profileAvatar'>
            <Text className='profileAvatarText'>{initials(displayName)}</Text>
          </View>
          <View className='profileInfo'>
            <Text className='profileName'>{displayName}</Text>
            <Text className='profileUsername'>
              {account.username ? `@${account.username}` : '@未设置用户名'}
            </Text>
          </View>
          <Text className='profileBadge'>已登录</Text>
        </View>

        <View className='qt-card'>
          <Text className='qt-section-title'>账号资料</Text>
          <View className='infoRow'>
            <Text className='infoLabel'>用户名</Text>
            <Text className='infoValue'>{account.username || '未设置'}</Text>
          </View>
          <View className='infoRow'>
            <Text className='infoLabel'>手机号</Text>
            <Text className='infoValue'>{account.phone ? maskPhone(account.phone) : '未绑定'}</Text>
          </View>
          <View className='infoRow'>
            <Text className='infoLabel'>邮箱</Text>
            <Text className='infoValue'>{account.email || '未绑定'}</Text>
          </View>
        </View>

        <View className='qt-card'>
          <Text className='qt-section-title'>账号管理</Text>
          <View
            className='linkRow'
            hoverClass='tap-hover'
            onClick={() => openExternalUrl(AUTH_LITE_URL)}
          >
            <View>
              <Text className='linkTitle'>身份云 Lite</Text>
              <Text className='linkDesc'>修改个人资料、密码与访问令牌。</Text>
            </View>
            <Text className='linkArrow'>›</Text>
          </View>
        </View>

        <Button className='qt-danger-button logoutButton' onClick={logout}>
          退出登录
        </Button>
      </>
    )
  }

  return (
    <View className='qt-page mine-page'>
      <View className='qt-header'>
        <Text className='qt-title'>我的</Text>
        <Text className='qt-subtitle'>量潮账号与个人资料。</Text>
      </View>

      {status === 'loading' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载账号信息…</Text>
        </View>
      ) : status === 'error' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载账号信息失败</Text>
          <Text className='qt-state-text'>{error}</Text>
          <Button className='qt-primary-button actionButton' onClick={() => { void loadAccount() }}>
            重试
          </Button>
          <Button className='qt-secondary-button actionButton' onClick={logout}>
            退出登录
          </Button>
        </View>
      ) : status === 'ready' && user ? (
        renderReady(user)
      ) : (
        renderGuest()
      )}
    </View>
  )
}
