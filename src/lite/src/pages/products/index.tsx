import { useCallback, useEffect, useState } from 'react'
import Taro, { usePullDownRefresh } from '@tarojs/taro'
import { View, Text, Button } from '@tarojs/components'

import FeatureCard from '../../components/FeatureCard'
import type { LiteProduct } from '../../models/product'
import { listLiteProducts } from '../../services/product_api'
import { describeError } from '../../services/http'
import { openFeature } from '../../utils/open_feature'
import './index.scss'

export default function ProductsPage() {
  const [products, setProducts] = useState<LiteProduct[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const loadProducts = useCallback(async (silent = false) => {
    if (!silent) {
      setLoading(true)
    }
    setError('')
    try {
      const list = await listLiteProducts()
      setProducts(list)
    } catch (err) {
      const message = describeError(err, '加载产品入口失败')
      if (silent) {
        Taro.showToast({ title: message, icon: 'none' })
      } else {
        setProducts([])
        setError(message)
      }
    } finally {
      if (!silent) {
        setLoading(false)
      }
    }
  }, [])

  useEffect(() => {
    void loadProducts()
  }, [loadProducts])

  usePullDownRefresh(() => {
    void loadProducts(true).finally(() => {
      void Taro.stopPullDownRefresh()
    })
  })

  const isMiniProgram = process.env.TARO_ENV !== 'h5'

  return (
    <View className='qt-page products-page'>
      <View className='qt-header'>
        <Text className='qt-title'>产品</Text>
        <Text className='qt-subtitle'>量潮云服务入口。</Text>
      </View>

      {loading ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-text'>正在加载产品入口…</Text>
        </View>
      ) : error ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>加载产品入口失败</Text>
          <Text className='qt-state-text'>{error}</Text>
          <Button className='qt-primary-button retryButton' onClick={() => { void loadProducts() }}>
            重试
          </Button>
        </View>
      ) : products.length === 0 ? (
        <View className='qt-card qt-state'>
          <Text className='qt-state-title'>暂无可用的产品入口</Text>
          <Text className='qt-state-text'>Provider 尚未返回 Lite 端产品入口。</Text>
          <Button className='qt-primary-button retryButton' onClick={() => { void loadProducts() }}>
            重新加载
          </Button>
        </View>
      ) : (
        <>
          {isMiniProgram ? (
            <Text className='platformHint'>在微信小程序中，点击卡片会复制入口链接，请在浏览器打开。</Text>
          ) : null}
          <View className='featureList'>
            {products.map(product => (
              <FeatureCard key={product.id} product={product} onOpen={openFeature} />
            ))}
          </View>
        </>
      )}
    </View>
  )
}
