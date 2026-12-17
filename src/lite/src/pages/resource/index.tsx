import { useCallback, useEffect, useState } from 'react'
import Taro, { useRouter } from '@tarojs/taro'
import { View, Text, Button } from '@tarojs/components'

import type { ProjectResourceDetail } from '../../models/project'
import { clearAccessToken, getAccessToken } from '../../services/auth_api'
import { ApiError } from '../../services/http'
import { getResource, getStoredTenant } from '../../services/project_api'
import { formatDateTime, formatSize } from '../../utils/format'
import './index.scss'

type Status = 'loading' | 'guest' | 'error' | 'ready'

export default function ResourcePage() {
  const router = useRouter()
  const tenant = router.params.tenant || getStoredTenant()
  const project = router.params.project || ''
  const category = router.params.category || ''
  const resourceName = router.params.name || ''

  const [status, setStatus] = useState<Status>('loading')
  const [detail, setDetail] = useState<ProjectResourceDetail | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    if (!getAccessToken()) {
      setStatus('guest')
      return
    }
    if (!tenant || !project || !category || !resourceName) {
      setError('缺少资源参数')
      setStatus('error')
      return
    }
    setStatus('loading')
    setError('')
    try {
      const result = await getResource(tenant, project, category, resourceName)
      setDetail(result)
      setStatus('ready')
      Taro.setNavigationBarTitle({ title: result.name })
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        clearAccessToken()
        setStatus('guest')
        return
      }
      setError(err instanceof Error ? err.message : '加载资源失败')
      setStatus('error')
    }
  }, [category, project, resourceName, tenant])

  useEffect(() => {
    void load()
  }, [load])

  return (
    <View className='qt-page resource-page'>
      {status === 'guest' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>登录后查看资源</Text>
          <Text className='qt-state-text'>资源按组织隔离，需要先登录量潮账号。</Text>
          <Button
            className='qt-primary-button actionButton'
            onClick={() => {
              void Taro.switchTab({ url: '/pages/mine/index' })
            }}
          >
            去登录
          </Button>
        </View>
      ) : status === 'loading' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载资源…</Text>
        </View>
      ) : status === 'error' ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载资源失败</Text>
          <Text className='qt-state-text'>{error}</Text>
          <Button className='qt-primary-button actionButton' onClick={() => { void load() }}>
            重试
          </Button>
        </View>
      ) : detail ? (
        <>
          <View className='qt-card'>
            <Text className='resourceTitle'>{detail.name}</Text>
            <View className='resourceMeta'>
              <Text className='metaText'>{category}</Text>
              <Text className='metaText'>{formatSize(detail.size)}</Text>
              {detail.updatedAt ? (
                <Text className='metaText'>{formatDateTime(detail.updatedAt)}</Text>
              ) : null}
            </View>
          </View>
          <View className='qt-card contentCard'>
            <Text className='resourceContent'>
              {detail.content || '（空资源）'}
            </Text>
          </View>
        </>
      ) : null}
    </View>
  )
}
