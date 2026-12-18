import { useCallback, useEffect, useState } from 'react'
import Taro, { usePullDownRefresh } from '@tarojs/taro'
import { View, Text, Button } from '@tarojs/components'

import FeatureCard from '../../components/FeatureCard'
import type { LiteApp } from '../../models/app'
import { listLiteApps } from '../../services/app_api'
import { describeError } from '../../services/http'
import { openFeature } from '../../utils/open_feature'
import './index.scss'

export default function AppsPage() {
  const [apps, setApps] = useState<LiteApp[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const loadApps = useCallback(async (silent = false) => {
    if (!silent) {
      setLoading(true)
    }
    setError('')
    try {
      const list = await listLiteApps()
      setApps(list)
    } catch (err) {
      const message = describeError(err, '加载应用入口失败')
      if (silent) {
        Taro.showToast({ title: message, icon: 'none' })
      } else {
        setApps([])
        setError(message)
      }
    } finally {
      if (!silent) {
        setLoading(false)
      }
    }
  }, [])

  useEffect(() => {
    void loadApps()
  }, [loadApps])

  usePullDownRefresh(() => {
    void loadApps(true).finally(() => {
      void Taro.stopPullDownRefresh()
    })
  })

  const isMiniProgram = process.env.TARO_ENV !== 'h5'

  return (
    <View className='qt-page apps-page'>
      <View className='qt-header'>
        <Text className='qt-title'>应用</Text>
        <Text className='qt-subtitle'>量潮云应用入口。</Text>
      </View>

      {loading ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载应用入口…</Text>
        </View>
      ) : error ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载应用入口失败</Text>
          <Text className='qt-state-text'>{error}</Text>
          <Button className='qt-primary-button retryButton' onClick={() => { void loadApps() }}>
            重试
          </Button>
        </View>
      ) : apps.length === 0 ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>暂无可用的应用入口</Text>
          <Text className='qt-state-text'>Provider 尚未返回 Lite 端应用入口。</Text>
          <Button className='qt-primary-button retryButton' onClick={() => { void loadApps() }}>
            重新加载
          </Button>
        </View>
      ) : (
        <>
          {isMiniProgram ? (
            <Text className='platformHint'>在微信小程序中，点击卡片会复制入口链接，请在浏览器打开。</Text>
          ) : null}
          <View className='featureList'>
            {apps.map(app => (
              <FeatureCard key={app.id} app={app} onOpen={openFeature} />
            ))}
          </View>
        </>
      )}
    </View>
  )
}
